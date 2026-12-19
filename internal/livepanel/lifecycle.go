// Package livepanel hosts the RelayMeter window lifecycle independently of UI transport.
package livepanel

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type PanelPrefs struct {
	Enabled     bool    `json:"enabled"`
	FloatBall   bool    `json:"floatBall"`
	Top         bool    `json:"top"`
	Concurrent  bool    `json:"concurrent"`
	Extend      bool    `json:"extend"`
	Frameless   bool    `json:"frameless"`
	ToolsAlways bool    `json:"toolsAlways"`
	MinCols     int     `json:"minCols"`
	MaxCols     int     `json:"maxCols"`
	ToolsCap    int     `json:"toolsCap"`
	EpListVh    float64 `json:"epListVh"`
	Font        string  `json:"font"`
	Theme       string  `json:"theme"`
	Skin        string  `json:"skin"`
	Details     bool    `json:"details"`
	DoneSec     float64 `json:"doneSec"`
	ToolsSec    float64 `json:"toolsSec"`
	ThinkingSec float64 `json:"thinkingSec"`
	GapSec      float64 `json:"gapSec"`
	TextSec     float64 `json:"textSec"`
	BallX       int     `json:"ballX"`
	BallY       int     `json:"ballY"`
}

func DefaultPanelPrefs() PanelPrefs {
	return PanelPrefs{Enabled: false, FloatBall: true, Top: true, Concurrent: true, Extend: true, MinCols: 1, MaxCols: 6, ToolsCap: 30, EpListVh: 30, Font: "medium", Theme: "follow", Skin: "relaymeter", Details: true, DoneSec: 5, ToolsSec: 5, ThinkingSec: 3, GapSec: 7, TextSec: 5, BallX: -32000, BallY: -32000}
}
func (p *PanelPrefs) Normalize() {
	p.MinCols = max(1, min(6, p.MinCols))
	p.MaxCols = max(p.MinCols, min(6, p.MaxCols))
	p.ToolsCap = max(1, min(100, p.ToolsCap))
	p.EpListVh = max(5, min(90, p.EpListVh))
	p.DoneSec = max(1, min(300, p.DoneSec))
	p.ToolsSec = max(1, min(300, p.ToolsSec))
	p.ThinkingSec = max(1, min(600, p.ThinkingSec))
	p.GapSec = max(1, min(600, p.GapSec))
	p.TextSec = max(1, min(600, p.TextSec))
	if p.Font != "small" && p.Font != "medium" && p.Font != "large" {
		p.Font = "medium"
	}
	if p.Theme != "light" && p.Theme != "dark" && p.Theme != "day" && p.Theme != "follow" {
		p.Theme = "follow"
	}
	if p.Skin != "magpie" && p.Skin != "minimal" && p.Skin != "relaymeter" {
		p.Skin = "relaymeter"
	}
}
func LoadPanelPrefs(path string) (PanelPrefs, error) {
	p := DefaultPanelPrefs()
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return p, nil
	}
	if e != nil {
		return p, e
	}
	if e = json.Unmarshal(b, &p); e != nil {
		return p, fmt.Errorf("live panel settings: %w", e)
	}
	p.Normalize()
	return p, nil
}
func SavePanelPrefs(path string, p PanelPrefs) error {
	p.Normalize()
	b, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	tmp := path + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}

type panelRequest struct {
	State    State
	Last     time.Time
	ClearAt  time.Time
	TimedOut bool
}
type PanelView struct {
	Prefs          PanelPrefs      `json:"prefs"`
	Visible        bool            `json:"visible"`
	Expanded       bool            `json:"expanded"`
	AllHidden      bool            `json:"allHidden"`
	ManuallyHidden bool            `json:"manuallyHidden"`
	ShowOnStream   bool            `json:"showOnStream"`
	Ghost          string          `json:"ghost"`
	Streaming      bool            `json:"streaming"`
	Requests       map[string]bool `json:"requests"` // value: watchdog timeout badge
}

// Pool follows RelayMeter panel_pool.py. UI operations consume snapshots outside
// the lock, so neither a native window nor a slow SSE viewer can block requests.
type Pool struct {
	mu                                        sync.Mutex
	prefs                                     PanelPrefs
	rids                                      map[string]*panelRequest
	known                                     map[string]bool
	order                                     []string
	allHidden, manual, expanded, showOnStream bool
	nextWatch                                 time.Time
}

func NewPool(p PanelPrefs, now time.Time) *Pool {
	p.Normalize()
	return &Pool{prefs: p, rids: map[string]*panelRequest{}, known: map[string]bool{}, showOnStream: true, nextWatch: now.Add(10 * time.Second)}
}
func (p *Pool) syncMode() {
	if p.prefs.FloatBall {
		p.expanded = p.showOnStream && len(p.rids) > 0 && !p.allHidden && !p.manual
	}
}
func (p *Pool) Observe(s State, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	r, exists := p.rids[s.ID]
	if !exists {
		// assign runs once per request in RelayMeter; late deltas/replayed bus
		// snapshots must not resurrect cleared or nonconcurrent-displaced cards.
		if s.ID == "" || p.known[s.ID] {
			return
		}
		p.known[s.ID] = true
		p.order = append(p.order, s.ID)
		if len(p.order) > 256 {
			delete(p.known, p.order[0])
			p.order = p.order[1:]
		}
		if !p.prefs.Concurrent {
			clear(p.rids)
		}
		r = &panelRequest{}
		p.rids[s.ID] = r
		// The reference resets manual X for automatic dock mode (always_one=0)
		// and for the floating ball. No idle-persistent option exists since v0.176.
		if !p.allHidden {
			p.manual = false
			if !p.prefs.FloatBall {
				p.expanded = true
			}
		}
	}
	r.State = s
	r.Last = now
	if s.Phase == "done" {
		r.ClearAt = now.Add(time.Duration(p.prefs.DoneSec * float64(time.Second)))
	} else {
		r.ClearAt = time.Time{}
		r.TimedOut = false
	}
	if !exists && !p.allHidden {
		p.syncMode()
	}
}
func (p *Pool) Tick(now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	removed := false
	for id, r := range p.rids {
		if !r.ClearAt.IsZero() && !now.Before(r.ClearAt) {
			delete(p.rids, id)
			removed = true
		}
	}
	if !now.Before(p.nextWatch) {
		p.nextWatch = now.Add(10 * time.Second)
		for _, r := range p.rids {
			if !r.ClearAt.IsZero() {
				continue
			}
			limit := 90.0
			if r.State.Text != "" {
				limit = p.prefs.TextSec
			} else if r.State.ThinkingDone {
				limit = p.prefs.GapSec
			} else if r.State.Thinking != "" {
				limit = p.prefs.ThinkingSec
			}
			if now.Sub(r.Last).Seconds() > limit {
				r.TimedOut = true
				r.ClearAt = now.Add(time.Duration(p.prefs.DoneSec * float64(time.Second)))
			}
		}
	}
	if removed && len(p.rids) == 0 {
		p.expanded = false
		p.manual = false
	}
	if removed {
		p.syncMode()
	}
}
func (p *Pool) SetPrefs(v PanelPrefs) {
	p.mu.Lock()
	defer p.mu.Unlock()
	v.Normalize()
	ballChanged := p.prefs.FloatBall != v.FloatBall
	concurrencyOff := p.prefs.Concurrent && !v.Concurrent
	p.prefs = v
	if concurrencyOff {
		clear(p.rids)
		p.expanded = false
		p.manual = false
	}
	if ballChanged && !v.FloatBall {
		p.expanded = true
		p.manual = false
	}
	p.syncMode()
}
func (p *Pool) ClosePanel() { p.mu.Lock(); defer p.mu.Unlock(); p.expanded = false; p.manual = true }
func (p *Pool) BallClick() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.prefs.FloatBall || p.allHidden || !p.prefs.Enabled {
		return
	}
	p.showOnStream = !p.showOnStream
	p.manual = false
	p.syncMode()
}
func (p *Pool) ToggleAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.allHidden = !p.allHidden
}
func (p *Pool) View() PanelView {
	p.mu.Lock()
	defer p.mu.Unlock()
	v := PanelView{Prefs: p.prefs, AllHidden: p.allHidden, ManuallyHidden: p.manual, ShowOnStream: p.showOnStream, Requests: map[string]bool{}}
	for id, r := range p.rids {
		v.Requests[id] = r.TimedOut
	}
	v.Visible = p.prefs.Enabled && !p.allHidden && (p.prefs.FloatBall || p.expanded && !p.manual)
	v.Expanded = p.expanded
	v.Ghost = "idle"
	if !p.showOnStream {
		v.Ghost = "done"
	} else if len(p.rids) > 0 {
		v.Ghost = "flow"
	}
	v.Streaming = len(p.rids) > 0 && !p.showOnStream
	return v
}
