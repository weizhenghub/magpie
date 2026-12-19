// Package livepanel is the optional, in-memory RelayMeter observation channel.
// It never queues work on the model stream and never keeps credentials.
package livepanel

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"
)

type State struct {
	Type         string         `json:"type"`
	ID           string         `json:"request_id"`
	Started      float64        `json:"started_at"`
	Updated      int64          `json:"updated_ms"`
	Platform     string         `json:"platform"`
	Model        string         `json:"model"`
	ClientModel  string         `json:"client_model"`
	Upstream     string         `json:"upstream"`
	Phase        string         `json:"phase"`
	Activity     string         `json:"activity,omitempty"`
	Inbound      string         `json:"inbound_wire"`
	Outbound     string         `json:"outbound_wire"`
	Text         string         `json:"assistant_text"`
	Thinking     string         `json:"thinking_text"`
	ThinkingDone bool           `json:"thinking_done,omitempty"`
	Tools        string         `json:"tool_use_json,omitempty"`
	Usage        map[string]int `json:"usage_live,omitempty"`
	Error        string         `json:"error,omitempty"`
	Bytes        int64          `json:"bytes_received"`
	FirstByte    int64          `json:"first_byte_ms,omitempty"`
	LastByte     int64          `json:"last_byte_ms,omitempty"`
	Tries        int            `json:"tries"`
	Status       int            `json:"status,omitempty"`
	Truncated    bool           `json:"truncated,omitempty"`
}

type Bus struct {
	mu          sync.Mutex
	states      map[string]json.RawMessage
	order       []string
	subscribers map[chan json.RawMessage]struct{}
	dropped     atomic.Uint64
}

func New() *Bus {
	return &Bus{states: map[string]json.RawMessage{}, subscribers: map[chan json.RawMessage]struct{}{}}
}

// Publish copies the whole state before handing it to a reader. A slow viewer
// is disconnected and reconnects to a fresh snapshot; the request never waits.
func (b *Bus) Publish(s State) {
	s.Type = "delta"
	if s.Phase == "done" {
		s.Type = "done"
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.states[s.ID]; !ok {
		b.order = append(b.order, s.ID)
	}
	b.states[s.ID] = raw
	// Preserve active requests first; cap retained records at 64.
	for len(b.order) > 64 {
		victim := -1
		for i, id := range b.order {
			var old State
			_ = json.Unmarshal(b.states[id], &old)
			if old.Phase == "done" {
				victim = i
				break
			}
		}
		if victim < 0 {
			victim = 0
		}
		delete(b.states, b.order[victim])
		b.order = append(b.order[:victim], b.order[victim+1:]...)
	}
	for ch := range b.subscribers {
		select {
		case ch <- raw:
		default:
			delete(b.subscribers, ch)
			close(ch)
			b.dropped.Add(1)
		}
	}
}

func (b *Bus) Subscribe() (<-chan json.RawMessage, func()) {
	b.mu.Lock()
	ch := make(chan json.RawMessage, 128)
	for _, id := range b.order {
		ch <- b.states[id]
	}
	b.subscribers[ch] = struct{}{}
	b.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			if _, ok := b.subscribers[ch]; ok {
				delete(b.subscribers, ch)
				close(ch)
			}
		})
	}
}

func (b *Bus) Snapshot() []json.RawMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]json.RawMessage, 0, len(b.order))
	for _, id := range b.order {
		out = append(out, append(json.RawMessage(nil), b.states[id]...))
	}
	return out
}

func Now() int64 { return time.Now().UnixMilli() }

var active atomic.Pointer[Bus]

// Enable is explicit: ordinary Magpie builds keep this observation off.
func Enable(b *Bus) func() { old := active.Swap(b); return func() { active.Store(old) } }
func Active() *Bus         { return active.Load() }
