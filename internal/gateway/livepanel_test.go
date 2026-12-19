package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/livepanel"
	"github.com/yetone/magpie/internal/provider"
)

func TestLivePanelRetry(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer first" {
			w.WriteHeader(429)
			io.WriteString(w, `{"error":{"message":"rate limited"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: "+`{"choices":[{"delta":{"content":"backup answered"}}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{ID: "plan", Name: "Plan", Key: "first", Chat: up.URL + "/v1", Models: []string{"m1"}, Keys: []provider.KeyAccount{{Key: "backup", Name: "Backup"}}}); err != nil {
		t.Fatal(err)
	}
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	code, body := post(t, "/v1/chat/completions", `{"model":"plan/m1","messages":[{"role":"user","content":"hi"}],"stream":true}`)
	s := lastLive(t, b)
	if code != 200 || !strings.Contains(body, "backup answered") || s.Text != "backup answered" || s.Tries < 2 || s.Phase != "done" || s.Error != "" {
		t.Fatalf("retry observation lost: HTTP %d state=%+v body=%s", code, s, body)
	}
}

func lastLive(t *testing.T, b *livepanel.Bus) livepanel.State {
	t.Helper()
	ss := b.Snapshot()
	if len(ss) == 0 {
		t.Fatal("live sidebar did not receive request state")
	}
	var s livepanel.State
	if err := json.Unmarshal(ss[len(ss)-1], &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLivePanelRealGateway(t *testing.T) {
	setup(t, provider.Chat, &fake{reply: sse(`data: {"id":"c","choices":[{"delta":{"reasoning_content":"thinking"}}]}`, `data: {"id":"c","choices":[{"delta":{"content":"hello"}}]}`, `data: {"id":"c","choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":3}}`, `data: [DONE]`)})
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	code, out := post(t, "/v1/chat/completions", `{"model":"fake/m1","messages":[{"role":"user","content":"Hi"}],"stream":true}`)
	if code != 200 || !strings.Contains(out, "hello") {
		t.Fatalf("client response lost: %d %s", code, out)
	}
	s := lastLive(t, b)
	if s.Text != "hello" || s.Thinking != "thinking" || s.Phase != "done" || s.Error != "" {
		t.Fatalf("wrong live state: %+v", s)
	}
	if s.Tries < 1 || s.Upstream != "Fake" || s.Bytes == 0 || s.LastByte == 0 {
		t.Fatalf("actual upstream evidence missing: %+v", s)
	}
	if s.Usage["input_tokens"] != 12 || s.Usage["output_tokens"] != 3 {
		t.Fatalf("usage wrong: %+v", s.Usage)
	}
	raw, _ := json.Marshal(s)
	if bytes.Contains(raw, []byte(`"key"`)) {
		t.Fatal("credentials entered the live channel")
	}
}

func TestLivePanelWireIsUnchangedAndFragments(t *testing.T) {
	for _, proto := range []provider.Protocol{provider.Chat, provider.Anthropic, provider.Responses} {
		t.Run(string(proto), func(t *testing.T) {
			b := livepanel.New()
			off := livepanel.Enable(b)
			defer off()
			var script string
			switch proto {
			case provider.Chat:
				script = "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\r\n\r\ndata: [DONE]\r\n\r\n"
			case provider.Anthropic:
				script = "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"你好\"}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
			case provider.Responses:
				script = "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"你好\"}\n\nevent: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"r\",\"status\":\"completed\",\"output\":[]}}\n\n"
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/", nil)
			w, _, done := observeLive(rec, req, proto, []byte(`{"model":"m","stream":true}`))
			for _, c := range []byte(script) {
				if _, err := w.Write([]byte{c}); err != nil {
					t.Fatal(err)
				}
			}
			done()
			if rec.Body.String() != script {
				t.Fatal("observer changed the client's wire bytes")
			}
			s := lastLive(t, b)
			if s.Text != "你好" || s.Error != "" {
				t.Fatalf("fragmented stream not observed: %+v", s)
			}
		})
	}
}

func TestLivePanelInterruptedCancelledAndDisabled(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", nil)
	w, r, _ := observeLive(rec, req, provider.Chat, nil)
	if w != rec || r != req {
		t.Fatal("disabled observation changed the path")
	}
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	w, _, done := observeLive(rec, req, provider.Chat, []byte(`{"stream":true}`))
	w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n"))
	done()
	if lastLive(t, b).Error == "" {
		t.Fatal("missing protocol end was shown as success")
	}
	ctx, cancel := context.WithCancel(context.Background())
	req = req.WithContext(ctx)
	_, _, done = observeLive(httptest.NewRecorder(), req, provider.Chat, []byte(`{"stream":true}`))
	cancel()
	done()
	if !strings.Contains(lastLive(t, b).Error, "取消") {
		t.Fatal("client cancellation wasn't distinguished")
	}
}

func TestLivePanelToolArgumentsAreLive(t *testing.T) {
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	w, _, done := observeLive(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), provider.Chat, []byte(`{"stream":true}`))
	io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"t\",\"type\":\"function\",\"function\":{\"name\":\"read\",\"arguments\":\"{\"}}]}}]}\n\n")
	s := lastLive(t, b)
	if !strings.Contains(s.Tools, "read") || s.Phase == "done" || s.Activity != "tool" {
		t.Fatalf("tool not available before completion: %+v", s)
	}
	io.WriteString(w, "data: [DONE]\n\n")
	done()
}

func TestLivePanelActivityFollowsDecodedStream(t *testing.T) {
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	w, _, done := observeLive(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), provider.Chat, []byte(`{"stream":true}`))
	defer done()
	for _, step := range []struct{ delta, activity string }{
		{`{"reasoning_content":"think"}`, "thinking"},
		{`{"content":"answer"}`, "text"},
	} {
		io.WriteString(w, "data: {\"choices\":[{\"delta\":"+step.delta+"}]}\n\n")
		if s := lastLive(t, b); s.Activity != step.activity {
			t.Fatalf("activity=%q, want %q", s.Activity, step.activity)
		}
	}
	io.WriteString(w, "data: [DONE]\n\n")
}

func TestLivePanelDisplayLimitNeverTruncatesClient(t *testing.T) {
	b := livepanel.New()
	off := livepanel.Enable(b)
	defer off()
	rec := httptest.NewRecorder()
	w, _, done := observeLive(rec, httptest.NewRequest("POST", "/", nil), provider.Chat, []byte(`{"stream":true}`))
	text := strings.Repeat("汉", 30000)
	raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": text}}}})
	script := "data: " + string(raw) + "\n\ndata: [DONE]\n\n"
	io.WriteString(w, script)
	done()
	s := lastLive(t, b)
	if !s.Truncated || len(s.Text) > liveTextLimit || rec.Body.String() != script {
		t.Fatal("display bounds altered the client's response")
	}
}
