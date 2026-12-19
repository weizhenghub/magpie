# Live stream sidebar

The desktop app can show an optional, always-on-top floating ball and
request-stream sidebar while agents use its gateway. The sidebar is a
RelayMeter-derived panel rendered in its own frameless WebView window. It is
disabled by default and opt-in from Settings › General; until it is enabled,
no sidebar WebView is created and the gateway installs no live observer. It is
currently hosted only by the Windows desktop app (`runtime.GOOS == "windows"`),
while the observation bus and lifecycle package are UI- and OS-independent.

## Responsibilities and boundaries

| Part | Responsibility | Source |
| --- | --- | --- |
| Observation bus | Holds the latest display state per request, retains at most 64 records (preferring active ones over done ones), and fans out copied JSON snapshots to subscribers without blocking the request. A slow subscriber is dropped and can reconnect for a fresh snapshot. `Enable` installs the process-wide active bus and returns a restore function; `Active` is nil while the sidebar is disabled. | [`bus.go`](../../internal/livepanel/bus.go) |
| Gateway observation | `observeLive` wraps a routed request's response writer and context only when a bus is active. `triedOn` records each provider/model attempt. `liveTransport` and `observeLiveUpstream` wrap the real upstream body to observe byte arrivals and protocol bytes without reading ahead or changing what is sent. | [`livepanel.go`](../../internal/gateway/livepanel.go), [`gateway.go`](../../internal/gateway/gateway.go), [`middleware.go`](../../internal/gateway/middleware.go), [`plugin_as_sent.go`](../../internal/gateway/plugin_as_sent.go) |
| Panel lifecycle | `Pool` turns observed request states into the sidebar view: opt-in prefs, floating-ball S1/S2 and docked modes, manual collapse, hide-all, completed-card retention, concurrency clearing and display-only idle watchdogs. Prefs load/save with range normalization and atomic rename. It consumes snapshots outside its lock. | [`lifecycle.go`](../../internal/livepanel/lifecycle.go) |
| HTTP surface | `Bus.Handler` serves `/events` (SSE), `/snapshot`, and the embedded RelayMeter assets under `assets/`. HTML responses carry a same-origin CSP and all panel responses are `no-store`. | [`http.go`](../../internal/livepanel/http.go), [`assets/`](../../internal/livepanel/assets) |
| Desktop host | On Windows, `startDesktopLivePanel` starts a random loopback listener and a guarded `/lab/*` control surface. It activates the observation bus only when prefs say enabled, lazily creates the overlaid WebView window after the GUI attaches, and injects the Settings row script into Magpie's own page. | [`livepanel_desktop.go`](../../internal/gui/livepanel_desktop.go), [`app.go`](../../internal/gui/app.go) |
| Window lifecycle | `livePanelHost` subscribes to the bus, advances the pool, applies visibility, geometry, docking, drag and animation on the UI thread, and caches main-window geometry so lightweight mode can destroy and recreate the main window without moving the ball. | [`livepanelhost.go`](../../internal/gui/livepanelhost.go) |
| Settings and presentation | `magpie_settings.js` adds Settings › General controls and shortcuts; `magpie_status.js` owns labels, metrics and error text; `magpie_bridge.js`, `magpie_connect.js` and `live_panel.js` connect the RelayMeter page to `/lab/*` and `/events`. | [`magpie_settings.js`](../../internal/livepanel/assets/magpie_settings.js), [`magpie_status.js`](../../internal/livepanel/assets/magpie_status.js), [`live_panel.js`](../../internal/livepanel/assets/live_panel.js) |

## Runtime path

1. On a Windows GUI launch, `Run` calls `startDesktopLivePanel` after
   `keepWebData` and before building the page handler. It loads
   `<config>/live-panel.json` (missing file means defaults, with `enabled:
   false`), opens a loopback listener on `127.0.0.1:0`, creates a random
   per-run access key, and wraps the GUI handler with `wrap`. If settings load
   or listener setup fails, `Run` logs `live sidebar: …` and continues without
   the sidebar; the gateway and main window are unaffected. Non-Windows and
   `nogui` builds do not start the host.
2. While disabled, `syncObserver(false)` leaves `livepanel.Active()` nil,
   `attach` creates no sidebar window, and gateway requests call `observeLive`,
   which immediately returns the original writer and request with a no-op
   cleanup. The wrapped Magpie page can still load the Settings script so the
   user can turn the sidebar on.
3. Enabling the sidebar (Settings › General or `POST /lab/prefs` with
   `"enabled": true`) saves prefs through `SavePanelPrefs`, calls
   `pool.SetPrefs`, enables the bus with `syncObserver(true)` and schedules
   `ensurePanel` on the UI thread. `makePanel` creates the hidden 56×56
   frameless, transparent, always-on-top Wails WebView window at the keyed
   `/live/` URL. When its page finishes loading, `whenLoaded` starts
   `livePanelHost.watch`; the sidebar does not wait for the main window's
   navigation and is not tied to its lifetime.
4. For every routed request, `serveAgent` calls `observeLive` before
   decoding or forwarding. With an active bus it creates a `liveRun`, publishes
   an initial state and wraps the response writer; `triedOn` updates the
   selected upstream/model and try count; `liveTransport.RoundTrip` (or
   `observeLiveUpstream` for provider/plugin responses, before `gotDown` wraps
   the body) wraps the upstream body in `liveBody`. `liveBody.Read` counts real
   bytes received, first-byte latency and last-byte time as the existing code
   reads them, without reading ahead. `liveWriter.Write` sends the original
   client bytes first and only then parses a copy of the response for SSE
   events, tool calls, thinking/text, usage and protocol end markers.
5. At request cleanup, remaining non-streaming buffered bytes are decoded,
   missing end markers or client cancellation are recorded as errors, and a
   final `done` state is published. The panel then shows completion or failure
   and retains the card for `doneSec`.
6. The bus publishes each state snapshot to its subscribers: the sidebar page
   receives `/events` SSE (plus a `: alive` comment every 10 s and a fresh
   snapshot on reconnect) and polls `/lab/panel` for prefs and view state. The
   desktop host consumes the same bus through `Subscribe`, calls
   `pool.Observe` and `pool.Tick` on a 22 ms tick, and applies `pool.View` to
   the WebView window under `application.InvokeSync`.
7. The sidebar's page bridge calls `POST /lab/window` for user actions:
   collapse (`hide`), hide/restore all (`toggle`), ball click (`ball`), topmost
   toggle (`top`), column layout (`layout`), content height (`height`) and
   floating drag (`dragstart`, `geometry`, `dragend`). Drag-end near the main
   window's right edge docks the panel, saving `floatBall: false`; the host
   anchors a floating ball at the main window's top-right by default, animates
   width/height changes with a 704 ms quartic ease-out, and clamps geometry to
   the nearest screen's work area.
8. Turning the setting off stops the observation bus (`syncObserver(false)`),
   hides the panel through the pool and leaves the hidden WebView window until
   app exit. `close` restores the bus, cancels the watcher context and closes
   the loopback server.

## Observation contract and limits

- Observation is passive. It never changes routing, request headers, status
  codes or response bytes. `liveWriter.Write` forwards `p` to the underlying
  writer before reading a bounded copy for display, and `liveTransport` only
  wraps the body returned by the real transport.
- `triedOn` records provider name or id, model and try count without storing
  credentials or API keys. The UI renders API keys as the localized hidden
  placeholder.
- Display state is bounded: assistant text and thinking text are each capped at
  64 KiB with UTF-8-safe truncation; at most 30 tool calls are tracked; the
  pending parse buffer is capped at 1 MiB; progress publishes with large
  cumulative text are throttled to about 10 Hz and byte-only updates to 200 ms,
  while small states (including tests) and terminal `done` states publish
  immediately. Truncation sets `truncated` so the sidebar can explain that
  the client response is unaffected.
- `Bus.Publish` marshals and stores a complete snapshot (at most 64 retained,
  done records evicted first) and sends it non-blockingly to subscriber
  channels of capacity 128. A subscriber that falls behind is closed and
  removed, never waited on; `/events` exits and reconnects to a fresh
  snapshot. The sidebar UI keeps at most 192 states, prefers evicting finished
  ones and strips large assistant/thinking fields from finished SSE states.
- The pool keeps a bounded 256-entry history of seen request IDs so a late
  delta or replayed snapshot cannot resurrect a cleared or displaced card.
- Error strings stored in state are fixed identifiers for gateway conditions
  (client cancel/close, stream ended without an end marker, gateway HTTP
  status, client write failure, protocol decode error). Presentation code
  translates recognized ones through `errorText`; raw observation tests keep
  asserting the stable state values.

## Panel lifecycle and preferences

`DefaultPanelPrefs` is disabled (`Enabled: false`) and otherwise defaults to a
floating, always-on-top, concurrent, auto-extending sidebar with `minCols: 1`,
`maxCols: 6`, `toolsCap: 30`, `font: "medium"`, `theme: "follow"`,
`skin: "relaymeter"`, details on, completion retention 5 s and idle limits of
3–7 s. `Normalize` clamps every range and rejects unknown font, theme and skin
values. Prefs live at `<appdir config>/live-panel.json`; saves create the
directory with 0700, write a 0600 `.tmp` file and rename it into place.
Corrupt preferences make `newLivePanelHost` fail, which the app logs without
blocking startup.

- **Floating ball:** `FloatBall && Enabled` shows the window; `showOnStream`
  toggles between S1 (auto-expand when requests arrive) and S2 (stay
  collapsed), controlled by clicking the ball (`BallClick`). A manual close
  (`ClosePanel`, X) collapses and sets `manual`; a new request clears manual
  collapse unless all cards are hidden (`allHidden`).
- **Docked:** turning floating ball off, or dragging the panel to the main
  window's right edge, docks the panel beside the main window; it shows while
  enabled and expanded, and `SetPrefs` expands it when switching from floating
  to docked. `Visible` is `Enabled && !allHidden && (FloatBall || expanded &&
  !manual)`.
- **Concurrency:** with `concurrent: false`, observing a new request clears
  existing cards so only one request is displayed; turning concurrency off
  also clears the current set.
- **Retention and watchdog:** `done` cards clear after `DoneSec`. Every 10 s,
  a non-done card with no update past its stage threshold (90 s while waiting
  for the first upstream byte, or `ThinkingSec`, `TextSec`, `GapSec` for
  thinking, text and thinking-done gaps) is marked timed-out, shows the
  timeout badge for `DoneSec`, then clears. The watchdog is display-only; it
  never cancels or alters the upstream request. When the last card clears,
  expansion and manual state reset.
- **Ghost view:** `View` reports `idle`, `done` (not showing on stream) or
  `flow` (requests present), plus `Streaming` when requests are present but
  the floating ball is in S2; the page uses these to draw the cap state.

## Security and failure behavior

The desktop host listens only on `127.0.0.1` at an ephemeral port and creates
a fresh 24-byte random hex key per run. Requests to that listener must have the
exact `Host` of the listener and either no `Origin` or that same origin. The
first navigation with `?panelkey=<key>` compares the key in constant time,
sets an `HttpOnly`, `SameSite=Strict` cookie (`Path=/`), strips the query and
redirects with 303; later requests compare the cookie in constant time. The
in-process Wails asset handler is trusted desktop UI and serves the wrapped
`/live/` and `/lab/` paths directly, never exposed on a network interface.
`/lab/prefs` and `/lab/window` limit request bodies to 4 KiB and 1 KiB and
reject malformed JSON; `/lab/window` rejects unknown actions with 400.
`/lab/panel` reads appearance with `settings.LoadChecked()` and answers 503 if
settings cannot be read. The server has a 10 s read-header timeout.

The settings script only runs in the desktop-wrapped Magpie page, so raw
browser GUI assets and browser-mode pages are untouched. The extra WebView
window is created lazily only after the user enables the sidebar, keeping the
default Windows launch free of a second WebView2 renderer and keeping the
gateway free of per-request observation. If the sidebar host fails to start,
the app logs the error and continues. When disabled, `/lab/panel` still
returns the off state and the Settings row remains usable so the user can opt
in; no gateway state is retained beyond the disabled bus.

## Localization and licensing

The sidebar follows Magpie's language and its light/dark appearance. The host
reads `settings.LoadChecked()` and `uilang.Pick` in `/lab/panel`; the sidebar
bridge propagates `appearance.lang` to `live_panel.js` (persisted for the
WebView) and `appearance.theme` to the skin renderer. Settings controls are
injected into the English-source Magpie page and carry translations for all
six targets: `zh`, `zh-TW`, `ja`, `de`, `ko` and the English base. Sidebar
page strings, gateway error text, connection banners, tooltips, metrics and
status strings have the same six-language coverage; the Korean strings follow
the project glossary and the `translating.md` punctuation rules. A language
change from Magpie reloads the sidebar so one-way text translation is not
applied twice.

The RelayMeter-derived page, styles and scripts are MIT-licensed by the
RelayMeter Authors; the license text is kept at
[`internal/livepanel/RELAYMETER-LICENSE`](../../internal/livepanel/RELAYMETER-LICENSE)
and the assets are listed in the repository's `THIRD_PARTY_NOTICES`.

## Verification

Focused package tests:

```sh
go test ./internal/livepanel
go test -tags nogui ./internal/gateway -run 'TestLivePanel'
go test ./internal/gui -run 'TestDesktopLivePanel'
go test -tags nogui ./internal/gateway ./internal/livepanel
node --test internal/livepanel/testdata/magpie_status.test.cjs
node --test internal/gui/tests/i18n-keys.test.cjs internal/gui/tests/i18n-en-no-cjk.test.cjs internal/gui/tests/nav-timeout.test.cjs
```

The gateway tests cover retries, real gateway wiring, unchanged wire bytes and
fragmented events, cancellation/timeout/disabled behavior, live tool arguments
and heavy stream limits. The GUI tests cover the loopback guard, cookie
authentication, cross-origin/Host refusal, appearance propagation, default
disabled state, opt-in/opt-out observation switching, and page/API wrapping.
`live_panel` lifecycle and bus tests cover snapshots, slow viewers, bounded
retention, S1/S2/dock transitions, watchdog timers, replay non-resurrection and
opt-in defaults. The browser GUI test suite (Chromium/WebKit, every language,
narrow widths) is not part of these focused commands and should be run for
changes that alter the RelayMeter page layout or Magpie's Settings page.