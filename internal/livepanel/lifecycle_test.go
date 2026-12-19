package livepanel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

func enabledPanelPrefs() PanelPrefs {
	p := DefaultPanelPrefs()
	p.Enabled = true
	return p
}

func TestPanelIsOptInByDefault(t *testing.T) {
	p := DefaultPanelPrefs()
	if p.Enabled {
		t.Fatal("live sidebar must start off until the user switches it on")
	}
	pool := NewPool(p, time.Unix(1000, 0))
	pool.Observe(State{ID: "a", Phase: "streaming"}, time.Unix(1000, 0))
	if pool.View().Visible {
		t.Fatal("disabled sidebar became visible")
	}
}

func TestRelayMeterReferenceTrace(t *testing.T) {
	var fixture struct {
		Frames []struct {
			Op struct {
				Kind, ID string
				Seconds  int
			}
			Visible, Expanded, AllHidden, ManuallyHidden, ShowOnStream bool
			Rids                                                       []string
		}
	}
	raw, e := os.ReadFile("testdata/relaymeter-lifecycle.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &fixture); e != nil {
		t.Fatal(e)
	}
	now := time.Unix(1000, 0)
	pool := NewPool(enabledPanelPrefs(), now)
	for i, f := range fixture.Frames {
		switch f.Op.Kind {
		case "request", "delta":
			pool.Observe(State{ID: f.Op.ID, Phase: "streaming", Text: "text"}, now)
		case "done":
			pool.Observe(State{ID: f.Op.ID, Phase: "done"}, now)
		case "ball":
			pool.BallClick()
		case "close":
			pool.ClosePanel()
		case "toggle":
			pool.ToggleAll()
		case "advance":
			now = now.Add(time.Duration(f.Op.Seconds) * time.Second)
			pool.Tick(now)
		}
		v := pool.View()
		ids := []string{}
		for id := range v.Requests {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		if v.Visible != f.Visible || v.Expanded != f.Expanded || v.AllHidden != f.AllHidden || v.ManuallyHidden != f.ManuallyHidden || v.ShowOnStream != f.ShowOnStream || !reflect.DeepEqual(ids, f.Rids) {
			t.Fatalf("reference transition %d (%s): got %+v ids=%v; expected %+v", i, f.Op.Kind, v, ids, f)
		}
	}
}
func TestPanelWatchdogAndCompletion(t *testing.T) {
	for _, stage := range []string{"wait", "thinking", "gap", "text"} {
		t.Run(stage, func(t *testing.T) {
			now := time.Unix(1000, 0)
			pool := NewPool(enabledPanelPrefs(), now)
			s := State{ID: "r", Phase: "streaming"}
			if stage != "wait" {
				s.Thinking = "thinking"
			}
			if stage == "gap" {
				s.ThinkingDone = true
			}
			if stage == "text" {
				s.Text = "text"
			}
			pool.Observe(s, now)
			pool.Tick(now.Add(10 * time.Second))
			if got := pool.View().Requests["r"]; got != (stage != "wait") {
				t.Fatalf("stage %s wrong timeout: %v", stage, pool.View())
			}
			if stage != "wait" {
				pool.Tick(now.Add(15 * time.Second))
				if len(pool.View().Requests) != 0 || pool.View().Expanded {
					t.Fatal("timed out request did not clear and collapse")
				}
			}
		})
	}
	now := time.Unix(2000, 0)
	pool := NewPool(enabledPanelPrefs(), now)
	pool.Observe(State{ID: "r", Phase: "done"}, now)
	pool.Tick(now.Add(4999 * time.Millisecond))
	if len(pool.View().Requests) != 1 {
		t.Fatal("cleared too early")
	}
	pool.Tick(now.Add(5 * time.Second))
	if len(pool.View().Requests) != 0 || !pool.View().Visible || pool.View().Expanded {
		t.Fatal("done must leave only the idle cap")
	}
}
func TestPanelOffDockAndSettings(t *testing.T) {
	now := time.Unix(1000, 0)
	prefs := enabledPanelPrefs()
	prefs.FloatBall = false
	pool := NewPool(prefs, now)
	if pool.View().Visible {
		t.Fatal("dock must start hidden")
	}
	pool.Observe(State{ID: "a"}, now)
	if !pool.View().Visible {
		t.Fatal("dock did not pop for request")
	}
	pool.ClosePanel()
	pool.Observe(State{ID: "a"}, now)
	if pool.View().Visible {
		t.Fatal("same request undid X")
	}
	pool.Observe(State{ID: "b"}, now)
	if !pool.View().Visible {
		t.Fatal("new request must restore automatic dock")
	}
	prefs.Enabled = false
	pool.SetPrefs(prefs)
	pool.Observe(State{ID: "c"}, now)
	if pool.View().Visible {
		t.Fatal("request overrode disabled setting")
	}
	prefs.Concurrent = false
	prefs.Enabled = true
	pool.SetPrefs(prefs)
	pool.Observe(State{ID: "new"}, now)
	if len(pool.View().Requests) != 1 {
		t.Fatal("concurrency off kept old requests")
	}
	pool.Observe(State{ID: "c", Text: "late delta"}, now)
	if _, ok := pool.View().Requests["new"]; !ok {
		t.Fatal("displaced request resurrected and displaced the current request")
	}
	path := filepath.Join(t.TempDir(), "prefs.json")
	prefs.BallX = -700
	prefs.BallY = 124
	if e := SavePanelPrefs(path, prefs); e != nil {
		t.Fatal(e)
	}
	read, e := LoadPanelPrefs(path)
	if e != nil || read.BallX != -700 || read.BallY != 124 {
		t.Fatal(read, e)
	}
	if e = os.WriteFile(path, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = LoadPanelPrefs(path); e == nil {
		t.Fatal("corrupt settings silently reset")
	}
}

func TestClearedRequestCannotResurrect(t *testing.T) {
	now := time.Unix(1000, 0)
	p := NewPool(enabledPanelPrefs(), now)
	p.Observe(State{ID: "a", Phase: "done"}, now)
	p.Tick(now.Add(6 * time.Second))
	p.Observe(State{ID: "a", Phase: "done"}, now.Add(7*time.Second))
	if len(p.View().Requests) != 0 {
		t.Fatal("replayed snapshot resurrected completed request")
	}
}

func TestPanelAppearanceMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs.json")
	if err := os.WriteFile(path, []byte(`{"theme":"day","enabled":false,"ballX":123}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := LoadPanelPrefs(path)
	if err != nil || p.Theme != "day" || p.Enabled || p.BallX != 123 || p.Skin != "relaymeter" || !p.Details {
		t.Fatal(p, err)
	}
	p.Theme, p.Skin, p.Details = "follow", "magpie", false
	if err := SavePanelPrefs(path, p); err != nil {
		t.Fatal(err)
	}
	p, err = LoadPanelPrefs(path)
	if err != nil || p.Theme != "follow" || p.Skin != "magpie" || p.Details {
		t.Fatal(p, err)
	}
}
