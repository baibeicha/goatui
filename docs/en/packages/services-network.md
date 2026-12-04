# Package `network`

Import path: `github.com/baibeicha/goatui/pkg/services/network`

Package `network` provides an interactive HTTP/HTTPS inspector screen (`HTTPViewerScreen`) and asynchronous HTTP GET command (`FetchURLCmd`).

## Functions

- `FetchURLCmd(urlStr string) tea.Cmd`: Returns a `tea.Cmd` that performs an asynchronous HTTP GET request and emits `HTTPResponseMsg`.

## Types

### HTTPResponseMsg

Conveys the outcome of an asynchronous HTTP request.

Fields:
- `URL string`
- `StatusCode int`
- `StatusText string`
- `Duration time.Duration`
- `Headers http.Header`
- `Body string`
- `Err error`
- `Gen uint64`

### HTTPViewerScreen

Displays HTTP/HTTPS responses with status codes, headers, and formatted payloads. Embeds `window.BaseScreen` and has unexported fields.

- `NewHTTPViewerScreen(urlStr string) *HTTPViewerScreen`
- `(h *HTTPViewerScreen) Init() tea.Cmd`
- `(h *HTTPViewerScreen) OnMount(ctx *router.RouteContext)`
- `(h *HTTPViewerScreen) OnDestroy()`
- `(h *HTTPViewerScreen) Update(msg tea.Msg) (window.Screen, tea.Cmd)`
- `(h *HTTPViewerScreen) View(f *tea.Frame)`
- `(h *HTTPViewerScreen) ConsumesKey(k input.Key) bool`
