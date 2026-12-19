//go:build !nogui

package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/livepanel"
)

type livePanelHost struct {
	pool                           *livepanel.Pool
	bus                            *livepanel.Bus
	main, panel                    *application.WebviewWindow
	mainWindow                     func() *application.WebviewWindow
	ready                          bool
	mainX, mainY, mainW, mainH     int
	prefsMu                        sync.Mutex
	cols, contentH                 int
	dragging                       bool
	dragSource                     string
	dragAt                         time.Time
	visible                        bool
	targetW, targetH, fromW, fromH int
	animAt                         time.Time
	lastTop                        bool
	anchorSet                      bool
	anchorX, anchorY               int
}

func newLivePanelHost(b *livepanel.Bus) (*livePanelHost, error) {
	p, e := livepanel.LoadPanelPrefs(filepath.Join(appdir.Config(), "live-panel.json"))
	if e != nil {
		return nil, e
	}
	return &livePanelHost{pool: livepanel.NewPool(p, time.Now()), bus: b, cols: 1, lastTop: true, mainW: 1060, mainH: 760}, nil
}
func (h *livePanelHost) save(p livepanel.PanelPrefs) error {
	h.prefsMu.Lock()
	defer h.prefsMu.Unlock()
	if e := os.MkdirAll(appdir.Config(), 0700); e != nil {
		return e
	}
	if e := livepanel.SavePanelPrefs(filepath.Join(appdir.Config(), "live-panel.json"), p); e != nil {
		return e
	}
	h.pool.SetPrefs(p)
	return nil
}
func (h *livePanelHost) watch(ctx context.Context) {
	ch, unsubscribe := h.bus.Subscribe()
	defer func() { unsubscribe() }()
	tick := time.NewTicker(22 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case raw, ok := <-ch:
			if !ok {
				unsubscribe()
				ch, unsubscribe = h.bus.Subscribe()
				continue
			}
			var s livepanel.State
			if json.Unmarshal(raw, &s) == nil {
				h.pool.Observe(s, time.Now())
			}
		case now := <-tick.C:
			h.pool.Tick(now)
			application.InvokeSync(func() { h.apply(now) })
		}
	}
}
func (h *livePanelHost) area(x, y int) application.Rect {
	if s := application.ScreenNearestDipPoint(application.Point{X: x, Y: y}); s != nil {
		return s.WorkArea
	}
	return application.Rect{Width: 1920, Height: 1080}
}
func (h *livePanelHost) apply(now time.Time) {
	if !h.ready || h.panel == nil {
		return
	}
	v := h.pool.View()
	if h.lastTop != v.Prefs.Top {
		h.panel.SetAlwaysOnTop(v.Prefs.Top)
		h.lastTop = v.Prefs.Top
	}
	if !v.Visible {
		if h.visible {
			h.panel.Hide()
			h.visible = false
		}
		h.animAt = time.Time{}
		return
	}
	if h.dragging && now.Sub(h.dragAt) < time.Second {
		return
	}
	h.dragging = false
	mx, my, mw, mh := h.mainGeometry()
	bx, by := v.Prefs.BallX, v.Prefs.BallY
	if bx == -32000 || by == -32000 {
		if !h.anchorSet {
			h.anchorX, h.anchorY = mx+mw-56-8, my+8
			h.anchorSet = true
		}
		bx, by = h.anchorX, h.anchorY
	}
	area := h.area(bx, by)
	side := 400
	if v.Prefs.Extend {
		side = 400 * max(v.Prefs.MinCols, min(v.Prefs.MaxCols, h.cols))
	}
	x, y, w, height := mx+mw, my, side, mh
	if v.Prefs.FloatBall {
		x, y, w, height = bx, by, 56, 56
		if v.Expanded {
			w = 56 + min(side, max(400, area.X+area.Width-bx-4))
			height = 900
			if h.contentH >= 120 {
				height = h.contentH
			}
			height = min(height, area.Height)
		}
		x = max(area.X, min(area.X+area.Width-w, x))
		y = max(area.Y, min(area.Y+area.Height-height, y))
	} else {
		area = h.area(mx+mw, my)
		w = min(w, max(400, area.X+area.Width-x-4))
	}
	if !h.visible {
		h.panel.SetPosition(x, y)
		h.panel.SetSize(w, height)
		h.panel.Show()
		h.visible = true
		h.targetW, h.targetH = w, height
		h.animAt = time.Time{}
		return
	}
	h.panel.SetPosition(x, y)
	if w != h.targetW || height != h.targetH {
		h.fromW, h.fromH = h.panel.Size()
		h.targetW, h.targetH = w, height
		h.animAt = now
	}
	if !h.animAt.IsZero() {
		t := min(1.0, now.Sub(h.animAt).Seconds()/0.704)
		ease := 1 - math.Pow(1-t, 4)
		h.panel.SetSize(h.fromW+int(float64(w-h.fromW)*ease), h.fromH+int(float64(height-h.fromH)*ease))
		if t >= 1 {
			h.animAt = time.Time{}
		}
	}
	// The collapsed HWND is exactly the cap rectangle. Windows naturally
	// routes outside clicks to the underlying window, equivalent to the
	// reference's rectangular hover policy, without switching layered modes.
}
func (h *livePanelHost) action(action string, x, y, width, height, cols int, on bool, source string) error {
	switch action {
	case "hide":
		h.pool.ClosePanel()
	case "toggle":
		h.pool.ToggleAll()
	case "ball":
		h.pool.BallClick()
	case "top":
		p := h.pool.View().Prefs
		p.Top = on
		return h.save(p)
	case "layout":
		h.cols = max(1, min(6, cols))
	case "height":
		h.contentH = max(120, min(4000, height))
	case "dragstart":
		if h.pool.View().Prefs.FloatBall {
			h.dragging = true
			h.dragSource = source
			h.dragAt = time.Now()
			h.animAt = time.Time{}
		}
	case "geometry":
		if !h.pool.View().Prefs.FloatBall {
			return nil
		}
		h.dragging = true
		h.dragAt = time.Now()
		h.panel.SetPosition(max(-16000, min(16000, x)), max(-16000, min(16000, y)))
	case "dragend":
		if !h.dragging {
			return nil
		}
		h.dragging = false
		p := h.pool.View().Prefs
		p.BallX, p.BallY = h.panel.Position()
		if h.dragSource == "panel" {
			mx, my, mw, mh := h.mainGeometry()
			_, ph := h.panel.Size()
			if math.Abs(float64(p.BallX-mx-mw)) <= 40 && p.BallY+ph >= my-20 && p.BallY <= my+mh+20 {
				p.FloatBall = false
			}
		}
		return h.save(p)
	default:
		return fmt.Errorf("unknown panel action")
	}
	h.apply(time.Now())
	return nil
}

// Lightweight mode may destroy/recreate the main window while the gateway
// and floating cap remain alive. Keep the last geometry until it returns.
func (h *livePanelHost) mainGeometry() (int, int, int, int) {
	if h.mainWindow != nil {
		h.main = h.mainWindow()
	}
	if h.main != nil {
		w, height := h.main.Size()
		if w > 0 && height > 0 {
			h.mainX, h.mainY = h.main.Position()
			h.mainW, h.mainH = w, height
		}
	}
	return h.mainX, h.mainY, h.mainW, h.mainH
}
