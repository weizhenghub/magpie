//go:build !nogui

package gui

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/yetone/magpie/internal/livepanel"
	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/uilang"
)

type desktopLivePanel struct {
	host     *livePanelHost
	mux      *http.ServeMux
	server   *http.Server
	url      string
	stop     context.CancelFunc
	mu       sync.Mutex
	obsMu    sync.Mutex
	obsOff   func()
	obsOn    bool
	gui      *host
	closed   bool
	closeOne sync.Once
}

func startDesktopLivePanel() (*desktopLivePanel, error) {
	b := livepanel.New()
	ph, err := newLivePanelHost(b)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	keyBytes := make([]byte, 24)
	if _, err = rand.Read(keyBytes); err != nil {
		listener.Close()
		return nil, err
	}
	key := hex.EncodeToString(keyBytes)
	address := listener.Addr().String()
	origin := "http://" + address
	d := &desktopLivePanel{host: ph, mux: http.NewServeMux(), url: origin + "/live/?panelkey=" + key}
	d.mux.Handle("/live/", http.StripPrefix("/live", b.Handler()))
	d.mux.HandleFunc("GET /lab/panel", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		s, err := settings.LoadChecked()
		if err != nil {
			http.Error(w, "could not read Magpie appearance", 503)
			return
		}
		panelJSON(w, struct {
			livepanel.PanelView
			Appearance map[string]string `json:"appearance"`
		}{PanelView: ph.pool.View(), Appearance: map[string]string{
			"theme": s.Theme,
			"lang":  uilang.Pick(s.Lang, uilang.System),
		}})
	})
	d.mux.HandleFunc("GET /lab/geometry", func(w http.ResponseWriter, r *http.Request) {
		var x, y, width, height int
		application.InvokeSync(func() { x, y, width, height = ph.mainGeometry() })
		panelJSON(w, map[string]any{"ok": true, "x": x, "y": y, "w": width, "h": height, "docked": !ph.pool.View().Prefs.FloatBall})
	})
	d.mux.HandleFunc("POST /lab/prefs", func(w http.ResponseWriter, r *http.Request) {
		p := ph.pool.View().Prefs
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&p) != nil {
			http.Error(w, "invalid settings", 400)
			return
		}
		if err := ph.save(p); err != nil {
			http.Error(w, "could not save sidebar settings", 500)
			return
		}
		if p.Enabled {
			d.syncObserver(true)
			d.ensurePanel()
		} else {
			d.syncObserver(false)
		}
		w.WriteHeader(204)
	})
	d.mux.HandleFunc("POST /lab/window", func(w http.ResponseWriter, r *http.Request) {
		var v struct {
			Action, Source            string
			X, Y, Width, Height, Cols int
			On                        bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&v) != nil {
			http.Error(w, "invalid action", 400)
			return
		}
		var err error
		application.InvokeSync(func() {
			if ph.panel != nil {
				err = ph.action(v.Action, v.X, v.Y, v.Width, v.Height, v.Cols, v.On, v.Source)
			}
		})
		if err != nil {
			http.Error(w, "invalid panel operation", 400)
			return
		}
		w.WriteHeader(204)
	})
	d.server = &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address {
			http.Error(w, "host refused", 403)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != origin {
			http.Error(w, "origin refused", 403)
			return
		}
		if k := r.URL.Query().Get("panelkey"); k != "" && subtle.ConstantTimeCompare([]byte(k), []byte(key)) == 1 {
			http.SetCookie(w, &http.Cookie{Name: "panelkey", Value: key, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			q := r.URL.Query()
			q.Del("panelkey")
			r.URL.RawQuery = q.Encode()
			http.Redirect(w, r, r.URL.String(), 303)
			return
		}
		c, _ := r.Cookie("panelkey")
		if c == nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(key)) != 1 {
			http.Error(w, "sidebar authentication required", 403)
			return
		}
		d.mux.ServeHTTP(w, r)
	})}
	d.syncObserver(ph.pool.View().Prefs.Enabled)
	go d.server.Serve(listener)
	return d, nil
}

// syncObserver keeps the gateway's observation bus off while the optional
// sidebar is disabled, so a default Windows launch pays nothing per request.
func (d *desktopLivePanel) syncObserver(on bool) {
	d.obsMu.Lock()
	defer d.obsMu.Unlock()
	if on && !d.obsOn {
		d.obsOff = livepanel.Enable(d.host.bus)
		d.obsOn = true
	} else if !on && d.obsOn {
		if d.obsOff != nil {
			d.obsOff()
		}
		d.obsOff = nil
		d.obsOn = false
	}
}

func panelJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (d *desktopLivePanel) wrap(page http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/live/", d.mux)
	mux.Handle("/lab/", d.mux)
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			page.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		page.ServeHTTP(rec, r)
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.Header().Del("ETag")
		w.WriteHeader(rec.Code)
		w.Write(bytes.Replace(rec.Body.Bytes(), []byte("</body>"), []byte(`<script src="/live/magpie_settings.js"></script></body>`), 1))
	}))
	return mux
}

func (d *desktopLivePanel) attach(h *host) {
	d.mu.Lock()
	d.gui = h
	d.mu.Unlock()
	d.host.mainWindow = func() *application.WebviewWindow { return h.main }
	// The sidebar is opt-in. Until it is switched on, no sidebar WebView is
	// created, so the default budget of a Windows GUI launch is unchanged.
	if d.host.pool.View().Prefs.Enabled {
		d.makePanel()
	}
}

// ensurePanel creates the sidebar window on the UI thread after the setting
// turns it on. It is safe to call repeatedly.
func (d *desktopLivePanel) ensurePanel() {
	d.mu.Lock()
	ready := d.gui != nil && !d.closed
	d.mu.Unlock()
	if !ready {
		return
	}
	application.InvokeAsync(func() { d.makePanel() })
}

// makePanel makes the hidden overlay window once, on the UI thread, after the
// user enables the sidebar.
func (d *desktopLivePanel) makePanel() {
	d.mu.Lock()
	h, closed := d.gui, d.closed
	d.mu.Unlock()
	if h == nil || closed {
		return
	}
	ph := d.host
	if ph.panel != nil || !ph.pool.View().Prefs.Enabled {
		return
	}
	ph.panel = h.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "relaymeter-live", Title: "Magpie live stream", URL: d.url,
		Width: 56, Height: 56, MinWidth: 56, MinHeight: 56,
		Frameless: true, Hidden: true,
		BackgroundType: application.BackgroundTypeTransparent, BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		AlwaysOnTop: true,
		Windows:     application.WindowsWindow{HiddenOnTaskbar: true, DisableFramelessWindowDecorations: true},
	})
	w := ph.panel
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		ph.pool.ClosePanel()
		ph.apply(time.Now())
		e.Cancel()
	})
	// The sidebar waits for its own page to load instead of the main window's
	// navigation: the main window may be nil or recreated by lightweight mode,
	// while the sidebar can start independently.
	h.whenLoaded(w, func() {
		d.mu.Lock()
		if d.closed || ph.panel != w {
			d.mu.Unlock()
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		d.stop = cancel
		d.mu.Unlock()
		ph.ready = true
		go ph.watch(ctx)
	})
}

func (d *desktopLivePanel) close() {
	if d == nil {
		return
	}
	d.closeOne.Do(func() {
		d.mu.Lock()
		d.closed = true
		stop := d.stop
		d.mu.Unlock()
		d.syncObserver(false)
		if stop != nil {
			stop()
		}
		d.server.Close()
	})
}
