package livepanel

import (
	"encoding/json"
	"sync"
	"testing"
)

func TestSnapshotsAndSlowViewer(t *testing.T) {
	b := New()
	ch, stop := b.Subscribe()
	defer stop()
	s := State{ID: "one", Phase: "streaming", Text: "first", Usage: map[string]int{"output_tokens": 1}}
	b.Publish(s)
	s.Usage["output_tokens"] = 999
	s.Text = "changed"
	var got State
	if err := json.Unmarshal(<-ch, &got); err != nil {
		t.Fatal(err)
	}
	if got.Text != "first" || got.Usage["output_tokens"] != 1 {
		t.Fatalf("snapshot changed: %+v", got)
	}
	for i := 0; i < 200; i++ {
		b.Publish(s)
	}
	if b.dropped.Load() != 1 {
		t.Fatal("slow viewer must be detached without holding the request")
	}
	fresh, cancel := b.Subscribe()
	defer cancel()
	if len(<-fresh) == 0 {
		t.Fatal("reconnection must have a snapshot")
	}
}

func TestConcurrentPublishSubscribe(t *testing.T) {
	b := New()
	var wg sync.WaitGroup
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				_, stop := b.Subscribe()
				b.Publish(State{ID: "one", Text: "hi", Phase: "streaming"})
				b.Snapshot()
				stop()
			}
		}()
	}
	wg.Wait()
}

func TestRetentionBound(t *testing.T) {
	b := New()
	for i := 0; i < 100; i++ {
		b.Publish(State{ID: string(rune('a' + i)), Phase: "done"})
	}
	if len(b.Snapshot()) != 64 {
		t.Fatal("retained content is unbounded")
	}
}
