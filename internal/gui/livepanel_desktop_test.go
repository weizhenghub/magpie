//go:build !nogui

package gui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/livepanel"
	"github.com/yetone/magpie/internal/settings"
)

func TestDesktopLivePanelGuardAndSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	d, err := startDesktopLivePanel()
	if err != nil {
		t.Fatal(err)
	}
	defer d.close()
	base := strings.Split(d.url, "/live/")[0]
	r, err := http.Get(base + "/lab/panel")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal("unauthenticated panel accepted")
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	r, err = client.Get(d.url)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatal("sidebar could not authenticate")
	}
	mainPrefs := settings.Load()
	mainPrefs.Theme = "dark"
	mainPrefs.Lang = "de"
	if err := settings.Save(mainPrefs); err != nil {
		t.Fatal(err)
	}
	r, err = client.Get(base + "/lab/panel")
	if err != nil {
		t.Fatal(err)
	}
	var appearance struct {
		Appearance map[string]string `json:"appearance"`
	}
	err = json.NewDecoder(r.Body).Decode(&appearance)
	r.Body.Close()
	if err != nil || appearance.Appearance["theme"] != "dark" || appearance.Appearance["lang"] != "de" {
		t.Fatal("main appearance did not reach sidebar", appearance, err)
	}
	req, _ := http.NewRequest("GET", base+"/lab/panel", nil)
	req.Header.Set("Origin", "https://other.example")
	r, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal("cross-origin accepted")
	}
	r, err = client.Post(base+"/lab/prefs", "application/json", strings.NewReader(`{"enabled":true}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 204 || !d.host.pool.View().Prefs.Enabled || livepanel.Active() == nil {
		t.Fatal("master switch did not enable observation")
	}
	r, err = client.Post(base+"/lab/prefs", "application/json", strings.NewReader(`{"enabled":false}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 204 || d.host.pool.View().Prefs.Enabled || livepanel.Active() != nil {
		t.Fatal("master switch not applied")
	}
	req, _ = http.NewRequest("GET", base+"/lab/panel", nil)
	req.Host = "other.example"
	r, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal("foreign Host accepted")
	}
}

func TestDesktopLivePanelWrapPreservesPageAndAPI(t *testing.T) {
	d, err := startDesktopLivePanel()
	if err != nil {
		t.Fatal(err)
	}
	defer d.close()
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			io.WriteString(w, "<body>original</body>")
		} else {
			w.WriteHeader(202)
			io.WriteString(w, "original API")
		}
	})
	h := d.wrap(page)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(w.Body.String(), "original") || !strings.Contains(w.Body.String(), "magpie_settings.js") {
		t.Fatal("main page injection failed")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/example", nil))
	if w.Code != 202 || w.Body.String() != "original API" {
		t.Fatal("existing API replaced")
	}
}

func TestDesktopLivePanelStartsDisabledWithoutWindow(t *testing.T) {
	d, err := startDesktopLivePanel()
	if err != nil {
		t.Fatal(err)
	}
	defer d.close()
	if d.host.pool.View().Prefs.Enabled || d.host.pool.View().Visible {
		t.Fatal("sidebar must be opt-in")
	}
	if livepanel.Active() != nil {
		t.Fatal("gateway observation enabled before opt-in")
	}
	if d.host.panel != nil {
		t.Fatal("sidebar window created before opt-in")
	}
}
