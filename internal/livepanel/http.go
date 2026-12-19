package livepanel

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

//go:embed assets
var assets embed.FS

// Handler must be behind the host's same-origin/loopback guard. Native windows
// use their in-process asset handler; the lab HTTP host adds a per-run key.
func (b *Bus) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "stream unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		ch, cancel := b.Subscribe()
		defer cancel()
		io.WriteString(w, ": connected\n\n")
		f.Flush()
		tick := time.NewTicker(10 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case raw, ok := <-ch:
				if !ok {
					return
				}
				_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Second))
				if _, err := io.WriteString(w, "data: "+string(raw)+"\n\n"); err != nil {
					return
				}
				f.Flush()
			case <-tick.C:
				_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Second))
				if _, err := io.WriteString(w, ": alive\n\n"); err != nil {
					return
				}
				f.Flush()
			}
		}
	})
	mux.HandleFunc("GET /snapshot", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(b.Snapshot())
	})
	sub, _ := fs.Sub(assets, "assets")
	files := http.FileServer(http.FS(sub))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/" {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/ghost_panel.html"
			r = r2
		}
		if strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'")
		}
		files.ServeHTTP(w, r)
	}))
	return mux
}
