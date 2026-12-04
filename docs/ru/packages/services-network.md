# Пакет `network`

Путь импорта: `github.com/baibeicha/goatui/pkg/services/network`

Пакет `network` предоставляет экран HTTP/HTTPS-инспектора (`HTTPViewerScreen`) и асинхронную команду HTTP GET (`FetchURLCmd`).

## Функции

- `FetchURLCmd(urlStr string) tea.Cmd`: Возвращает `tea.Cmd`, выполняющую асинхронный HTTP GET запрос и отправляющую `HTTPResponseMsg`.

## Типы

### HTTPResponseMsg

Передаёт результат асинхронного HTTP-запроса.

Поля:
- `URL string`
- `StatusCode int`
- `StatusText string`
- `Duration time.Duration`
- `Headers http.Header`
- `Body string`
- `Err error`
- `Gen uint64`

### HTTPViewerScreen

Отображает HTTP/HTTPS-ответы со статусами, заголовками и форматированным телом. Встраивает `window.BaseScreen` и содержит неэкспортируемые поля.

- `NewHTTPViewerScreen(urlStr string) *HTTPViewerScreen`
- `(h *HTTPViewerScreen) Init() tea.Cmd`
- `(h *HTTPViewerScreen) OnMount(ctx *router.RouteContext)`
- `(h *HTTPViewerScreen) OnDestroy()`
- `(h *HTTPViewerScreen) Update(msg tea.Msg) (window.Screen, tea.Cmd)`
- `(h *HTTPViewerScreen) View(f *tea.Frame)`
- `(h *HTTPViewerScreen) ConsumesKey(k input.Key) bool`
