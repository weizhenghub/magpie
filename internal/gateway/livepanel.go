package gateway

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"encoding/json"
	"github.com/yetone/magpie/internal/livepanel"
	"github.com/yetone/magpie/internal/provider"
)

type liveKey struct{}

var liveSequence atomic.Uint64

const liveTextLimit = 64 << 10

type liveRun struct {
	mu               sync.Mutex
	bus              *livepanel.Bus
	state            livepanel.State
	decode           func(string, func(Event)) error
	proto            provider.Protocol
	pending          []byte
	streaming        bool
	stopped          bool
	lost             bool
	tool             int
	tools            []map[string]string
	lastProgressSize int
	lastPublish      time.Time
}

func observeLive(w http.ResponseWriter, r *http.Request, from provider.Protocol, body []byte) (http.ResponseWriter, *http.Request, func()) {
	b := livepanel.Active()
	if b == nil {
		return w, r, func() {}
	}
	now := time.Now()
	o := &liveRun{bus: b, proto: from, decode: decoder(from), tool: -1, streaming: streamOf(body), state: livepanel.State{
		ID: fmt.Sprintf("live-%x-%d", now.UnixMilli(), liveSequence.Add(1)), Started: float64(now.UnixMilli()) / 1000,
		Updated: now.UnixMilli(), Platform: agentOf(r), Model: modelOf(body), ClientModel: modelOf(body), Inbound: string(from), Phase: "calling",
	}}
	o.publish()
	lw := &liveWriter{ResponseWriter: w, run: o}
	r = r.WithContext(context.WithValue(r.Context(), liveKey{}, o))
	return lw, r, func() {
		o.mu.Lock()
		defer o.mu.Unlock()
		if !o.streaming && len(o.pending) > 0 && !o.lost {
			for _, ev := range wholeEvents(o.proto, o.pending) {
				data, _ := json.Marshal(ev.data)
				_ = o.decode(string(data), o.event)
			}
		}
		if r.Context().Err() != nil {
			o.state.Error = "客户端取消或连接已关闭"
		} else if o.state.Error == "" && o.streaming && !o.stopped {
			o.state.Error = "连接结束，未观察到协议结束标记"
		}
		o.state.Phase = "done"
		o.publish()
	}
}

func liveOf(ctx context.Context) *liveRun { o, _ := ctx.Value(liveKey{}).(*liveRun); return o }
func (o *liveRun) publish() {
	o.state.Updated = livepanel.Now()
	o.bus.Publish(o.state)
	o.lastPublish = time.Now()
}

// publishProgress limits large cumulative text streams to ~10 updates per
// second. Every chunk used to re-send up to 64 KiB of text over SSE, which
// made WebView2 retain large detached DOM/string buffers during long streams.
// Small states (including tests and status-only requests) stay immediate.
func (o *liveRun) publishProgress() {
	n := len(o.state.Text) + len(o.state.Thinking) + len(o.state.Tools)
	if o.state.Phase != "done" && n > 2048 && o.lastProgressSize > 0 && time.Since(o.lastPublish) < 100*time.Millisecond {
		return
	}
	o.lastProgressSize = n
	o.publish()
}
func (o *liveRun) tried(p provider.Provider, model string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state.Tries++
	o.state.Activity = ""
	o.state.Upstream = p.Name
	if o.state.Upstream == "" {
		o.state.Upstream = p.ID
	}
	o.state.Model = model
	o.state.Phase = "calling"
	o.publish()
}
func liveAppend(old, more string, truncated *bool) string {
	room := liveTextLimit - len(old)
	if room >= len(more) {
		return old + more
	}
	*truncated = true
	if room <= 0 {
		return old
	}
	more = more[:room]
	for !utf8.ValidString(more) && len(more) > 0 {
		more = more[:len(more)-1]
	}
	return old + more
}
func (o *liveRun) event(ev Event) {
	switch ev.Kind {
	case KText:
		o.state.Activity = "text"
		o.state.Text = liveAppend(o.state.Text, ev.Text, &o.state.Truncated)
	case KThink:
		o.state.Activity = "thinking"
		o.state.Thinking = liveAppend(o.state.Thinking, ev.Text, &o.state.Truncated)
	case KSig:
		o.state.Activity = "waiting_text"
		o.state.ThinkingDone = true
	case KToolStart:
		o.state.Activity = "tool"
		if len(o.tools) < 30 {
			o.tools = append(o.tools, map[string]string{"id": ev.ID, "name": ev.Name, "input": ""})
			o.tool = len(o.tools) - 1
		} else {
			o.tool = -1
			o.state.Truncated = true
		}
	case KToolArgs:
		o.state.Activity = "tool"
		if o.tool >= 0 {
			o.tools[o.tool]["input"] = liveAppend(o.tools[o.tool]["input"], ev.Text, &o.state.Truncated)
		}
	case KStart, KUsage:
		if o.state.Usage == nil {
			o.state.Usage = map[string]int{}
		}
		for k, v := range map[string]int{"input_tokens": ev.Usage.Input, "output_tokens": ev.Usage.Output, "cache_read_input_tokens": ev.Usage.CacheRead, "cache_creation_input_tokens": ev.Usage.CacheWrite} {
			if v > 0 {
				o.state.Usage[k] = v
			}
		}
	case KStop:
		o.stopped = true
	case KError:
		o.state.Error = liveAppend("", ev.Text, &o.state.Truncated)
	}
	if len(o.tools) > 0 {
		raw, _ := json.Marshal(o.tools)
		o.state.Tools = string(raw)
	}
}

type liveWriter struct {
	http.ResponseWriter
	run    *liveRun
	status int
}

func (w *liveWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *liveWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
	w.run.mu.Lock()
	w.run.state.Status = code
	w.run.mu.Unlock()
}
func (w *liveWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	n, err := w.ResponseWriter.Write(p) // deliver the original bytes first
	o := w.run
	o.mu.Lock()
	defer o.mu.Unlock()
	if n == 0 {
		return n, err
	}
	if !o.lost {
		if len(o.pending)+n > 1<<20 {
			o.pending = nil
			o.lost = true
			o.state.Truncated = true
		} else {
			o.pending = append(o.pending, p[:n]...)
			if o.streaming {
				// Find event boundaries before normalising CRLF: a write may end in CR.
				for {
					i, sep := bytes.Index(o.pending, []byte("\n\n")), 2
					j := bytes.Index(o.pending, []byte("\r\n\r\n"))
					if j >= 0 && (i < 0 || j < i) {
						i, sep = j, 4
					}
					if i < 0 {
						break
					}
					block := strings.ReplaceAll(string(o.pending[:i]), "\r\n", "\n")
					o.pending = o.pending[i+sep:]
					var data []string
					for _, line := range strings.Split(block, "\n") {
						if strings.HasPrefix(line, "data:") {
							data = append(data, strings.TrimPrefix(line[5:], " "))
						}
					}
					raw := strings.Join(data, "\n")
					if raw == "[DONE]" {
						o.stopped = true
					} else if raw != "" {
						var end struct {
							Type string `json:"type"`
						}
						_ = json.Unmarshal([]byte(raw), &end)
						if end.Type == "message_stop" {
							o.stopped = true
						}
						if o.state.Thinking != "" && o.state.Text == "" && (end.Type == "content_block_stop" || end.Type == "response.reasoning_summary_text.done") {
							o.state.ThinkingDone = true
						}
						if e := o.decode(raw, o.event); e != nil {
							o.state.Error = liveAppend("", e.Error(), &o.state.Truncated)
						}
					}
				}
			}
		}
	}
	if w.status >= 400 && o.state.Error == "" {
		o.state.Error = fmt.Sprintf("网关返回 HTTP %d", w.status)
	}
	if err != nil {
		o.state.Error = "客户端写入失败"
	}
	o.state.Phase = "streaming"
	o.publishProgress()
	return n, err
}
func (w *liveWriter) Flush() {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

// liveTransport observes real upstream byte arrivals (including heartbeat
// bytes) independently of client-facing text events. It never reads ahead.
type liveTransport struct{ http.RoundTripper }

func (t liveTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := t.RoundTripper.RoundTrip(r)
	o := liveOf(r.Context())
	if o == nil {
		return res, err
	}
	o.mu.Lock()
	if err != nil {
		o.state.Phase = "calling"
	} else {
		o.state.Outbound = "HTTP"
		switch {
		case strings.Contains(r.URL.Path, "/chat/completions"):
			o.state.Outbound = "chat"
		case strings.Contains(r.URL.Path, "/responses"):
			o.state.Outbound = "responses"
		case strings.Contains(r.URL.Path, "/messages"):
			o.state.Outbound = "anthropic"
		case strings.Contains(r.URL.Path, "GenerateContent"):
			o.state.Outbound = "gemini"
		}
		o.state.Phase = "waiting"
	}
	o.publish()
	o.mu.Unlock()
	if err == nil && res.Body != nil {
		res.Body = &liveBody{ReadCloser: res.Body, run: o}
	}
	return res, err
}

type liveBody struct {
	io.ReadCloser
	run *liveRun
}

// Provider plugins return a response without using the HTTP transport. Observe
// their returned stream at the same boundary, without reading it in advance.
func observeLiveUpstream(ctx context.Context, protocol string, res *http.Response) {
	o := liveOf(ctx)
	if o == nil || res == nil {
		return
	}
	o.mu.Lock()
	o.state.Outbound = protocol
	o.state.Phase = "waiting"
	o.publish()
	o.mu.Unlock()
	if res.Body != nil {
		if _, wrapped := res.Body.(*liveBody); !wrapped {
			res.Body = &liveBody{ReadCloser: res.Body, run: o}
		}
	}
}

func (b *liveBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		o := b.run
		o.mu.Lock()
		now := livepanel.Now()
		o.state.Bytes += int64(n)
		first := o.state.FirstByte == 0
		o.state.LastByte = now
		if first {
			o.state.FirstByte = now - int64(o.state.Started*1000)
		}
		o.state.Phase = "streaming"
		// Byte counters change on every upstream read; avoid re-marshalling a
		// multi-megabyte state for this alone. Text updates publish at 10 Hz,
		// and the terminal done state always publishes immediately.
		if first || o.lastPublish.IsZero() || time.Since(o.lastPublish) >= 200*time.Millisecond {
			o.publish()
		}
		o.mu.Unlock()
	}
	return n, err
}
