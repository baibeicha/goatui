package network

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/router"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
	"github.com/baibeicha/goatui/pkg/theme"
	"github.com/baibeicha/goatui/pkg/widgets"
	"github.com/baibeicha/goatui/pkg/window"
)

// HTTPResponseMsg conveys the outcome of an asynchronous HTTP request.
type HTTPResponseMsg struct {
	URL        string
	StatusCode int
	StatusText string
	Duration   time.Duration
	Headers    http.Header
	Body       string
	Err        error
	Gen        uint64
}

// FetchURLCmd returns a tea.Cmd that performs an asynchronous HTTP GET request.
func FetchURLCmd(urlStr string) tea.Cmd {
	return fetchURLWithContextCmd(context.Background(), urlStr, 0)
}

func fetchURLWithContextCmd(ctx context.Context, urlStr string, gen uint64) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()
		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
		if err != nil {
			return HTTPResponseMsg{
				URL:      urlStr,
				Duration: time.Since(start),
				Err:      err,
				Gen:      gen,
			}
		}

		resp, err := client.Do(req)
		duration := time.Since(start)
		if err != nil {
			return HTTPResponseMsg{
				URL:      urlStr,
				Duration: duration,
				Err:      err,
				Gen:      gen,
			}
		}
		defer resp.Body.Close()

		bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024)) // 512 KB cap
		if err != nil {
			return HTTPResponseMsg{
				URL:        urlStr,
				StatusCode: resp.StatusCode,
				StatusText: resp.Status,
				Duration:   duration,
				Headers:    resp.Header,
				Err:        err,
				Gen:        gen,
			}
		}

		// Prettify JSON if applicable
		bodyStr := string(bodyBytes)
		if strings.Contains(resp.Header.Get("Content-Type"), "json") {
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, bodyBytes, "", "  "); err == nil {
				bodyStr = pretty.String()
			}
		}

		return HTTPResponseMsg{
			URL:        urlStr,
			StatusCode: resp.StatusCode,
			StatusText: resp.Status,
			Duration:   duration,
			Headers:    resp.Header,
			Body:       bodyStr,
			Gen:        gen,
		}
	}
}

// HTTPViewerScreen displays HTTP/HTTPS responses with status codes, headers, and formatted payloads.
type HTTPViewerScreen struct {
	window.BaseScreen

	url          string
	loading      bool
	statusCode   int
	statusText   string
	duration     time.Duration
	headers      http.Header
	lines        []string
	scroll       int
	err          error
	showHeaders  bool
	isEditingURL bool
	urlInput     *widgets.TextInput

	requestGen uint64
	cancel     context.CancelFunc
}

// NewHTTPViewerScreen creates an HTTP inspector for the given URL.
func NewHTTPViewerScreen(urlStr string) *HTTPViewerScreen {
	urlIn := widgets.NewTextInput().
		SetPrompt("URL: ").
		SetPlaceholder("https://...")
	urlIn.SetValue(urlStr)
	urlIn.Blur()

	return &HTTPViewerScreen{
		url:         urlStr,
		loading:     urlStr != "",
		showHeaders: true,
		urlInput:    urlIn,
	}
}

// OnMount captures the target URL from the router context if specified.
func (h *HTTPViewerScreen) OnMount(ctx *router.RouteContext) {
	if ctx != nil {
		if u, ok := ctx.Params["url"]; ok && u != "" {
			h.url = u
		} else if strings.HasPrefix(ctx.Path, "http://") || strings.HasPrefix(ctx.Path, "https://") {
			h.url = ctx.Path
		}
	}
	if h.urlInput != nil {
		h.urlInput.SetValue(h.url)
	}
	h.loading = h.url != ""
}

// OnDestroy cancels any in-flight HTTP request when the screen is destroyed.
func (h *HTTPViewerScreen) OnDestroy() {
	h.cancelRequest()
}

func (h *HTTPViewerScreen) cancelRequest() {
	if h.cancel != nil {
		h.cancel()
		h.cancel = nil
	}
}

func (h *HTTPViewerScreen) startRequest() tea.Cmd {
	h.cancelRequest()
	if strings.TrimSpace(h.url) == "" {
		h.loading = false
		return nil
	}
	h.requestGen++
	gen := h.requestGen
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.loading = true
	h.err = nil
	return fetchURLWithContextCmd(ctx, h.url, gen)
}

// ConsumesKey returns true when the URL input field is focused/active.
func (h *HTTPViewerScreen) ConsumesKey(k input.Key) bool {
	return h.isEditingURL || (h.urlInput != nil && h.urlInput.Focused())
}

// Init begins the asynchronous HTTP request.
func (h *HTTPViewerScreen) Init() tea.Cmd {
	if h.url != "" {
		return h.startRequest()
	}
	return nil
}

// Update processes incoming response messages and scrolling keyboard inputs.
func (h *HTTPViewerScreen) Update(msg tea.Msg) (window.Screen, tea.Cmd) {
	switch m := msg.(type) {
	case HTTPResponseMsg:
		if m.Gen != 0 && m.Gen != h.requestGen {
			return h, nil
		}
		h.cancelRequest()
		h.loading = false
		h.statusCode = m.StatusCode
		h.statusText = m.StatusText
		h.duration = m.Duration
		h.headers = m.Headers
		h.err = m.Err
		h.scroll = 0
		if m.Body != "" {
			h.lines = strings.Split(m.Body, "\n")
		} else if m.Err != nil {
			h.lines = []string{fmt.Sprintf("HTTP Error: %v", m.Err)}
		} else {
			h.lines = nil
		}

	case tea.KeyMsg:
		if m.Key.IsRelease() {
			return h, nil
		}

		if h.isEditingURL && h.urlInput != nil {
			switch m.Key.Type {
			case input.KeyEsc:
				h.isEditingURL = false
				h.urlInput.SetValue(h.url)
				h.urlInput.Blur()
				return h, nil
			case input.KeyEnter:
				newURL := strings.TrimSpace(h.urlInput.Value())
				h.isEditingURL = false
				h.urlInput.Blur()
				if newURL != "" {
					h.url = newURL
					return h, h.startRequest()
				}
				return h, nil
			default:
				h.urlInput.HandleKey(m.Key)
				return h, nil
			}
		}

		noMods := !m.Key.HasCtrl() && !m.Key.HasAlt() && !m.Key.HasSuper()

		switch m.Key.Type {
		case input.KeyEsc:
			if h.loading {
				h.cancelRequest()
				h.loading = false
				h.statusText = "Canceled"
				h.lines = []string{"Request canceled."}
				h.scroll = 0
				return h, nil
			}
		case input.KeyUp:
			if h.scroll > 0 {
				h.scroll--
			}
		case input.KeyDown:
			if len(h.lines) > 0 && h.scroll < len(h.lines)-1 {
				h.scroll++
			}
		case input.KeyPgUp:
			h.scroll = max(0, h.scroll-15)
		case input.KeyPgDown:
			if len(h.lines) > 0 {
				h.scroll = max(0, min(len(h.lines)-1, h.scroll+15))
			} else {
				h.scroll = 0
			}
		case input.KeyHome:
			h.scroll = 0
		case input.KeyEnd:
			h.scroll = max(0, len(h.lines)-1)
		case input.KeyRune:
			if m.Key.Rune == 'l' && m.Key.HasCtrl() && !m.Key.HasAlt() && !m.Key.HasSuper() {
				h.isEditingURL = true
				if h.urlInput != nil {
					h.urlInput.SetValue(h.url)
					h.urlInput.Focus()
				}
				return h, nil
			}
			if noMods {
				switch m.Key.Rune {
				case 'r', 'R':
					return h, h.startRequest()
				case 'h', 'H':
					h.showHeaders = !h.showHeaders
				case 'e', 'E':
					h.isEditingURL = true
					if h.urlInput != nil {
						h.urlInput.SetValue(h.url)
						h.urlInput.Focus()
					}
				}
			}
		}

	case tea.MouseMsg:
		if m.Button == input.MouseWheelUp {
			if h.scroll > 0 {
				h.scroll = max(0, h.scroll-3)
			}
			return h, nil
		}
		if m.Button == input.MouseWheelDown {
			if len(h.lines) > 0 {
				h.scroll = max(0, min(len(h.lines)-1, h.scroll+3))
			}
			return h, nil
		}
	}

	return h, nil
}

// View draws the HTTP Inspector interface into the terminal frame buffer.
func (h *HTTPViewerScreen) View(f *tea.Frame) {
	area := f.Area()
	if area.IsEmpty() {
		return
	}

	curTheme := theme.Current()
	p := curTheme.Colors

	// Header summary box
	headerArea := buffer.NewRect(area.X, area.Y, area.Width, 3)
	f.Buffer.Fill(headerArea, cell.Cell{
		Rune:   ' ',
		Width:  1,
		FgType: cell.ColorDefault,
		BgType: p.Background.Type,
		Bg:     p.Background.Value,
	})

	statusColor := p.Success
	if h.statusCode >= 400 || h.err != nil {
		statusColor = p.Danger
	} else if h.statusCode >= 300 {
		statusColor = p.Warning
	}

	statusStr := fmt.Sprintf("[%d %s]", h.statusCode, h.statusText)
	if h.loading {
		statusStr = "[CONNECTING...]"
		statusColor = p.Accent
	} else if h.err != nil {
		statusStr = "[REQUEST FAILED]"
	} else if h.statusCode == 0 && h.statusText != "" {
		statusStr = fmt.Sprintf("[%s]", h.statusText)
		statusColor = p.Warning
	}

	urlArea := buffer.NewRect(area.X+2, area.Y, max(0, area.Width-4), 1)
	if h.isEditingURL && h.urlInput != nil {
		h.urlInput.Draw(f.Buffer, urlArea)
	} else {
		f.Buffer.SetStringAligned(urlArea, "[HTTP] URL: "+h.url, buffer.AlignLeft, p.Accent, p.Background, cell.AttrBold)
	}

	statusW := buffer.StringWidth(statusStr)
	f.Buffer.SetString(area.X+2, area.Y+1, statusStr, statusColor, p.Background, cell.AttrBold)
	metaX := area.X + statusW + 4
	metaW := max(0, area.Right()-metaX-1)
	if metaW > 0 {
		var meta string
		if h.loading {
			meta = "[Esc] Cancel | [E] Edit URL"
		} else {
			meta = fmt.Sprintf("Latency: %v | Lines: %d | [E] URL | [H] Headers | [R] Reload", h.duration.Round(time.Millisecond), len(h.lines))
		}
		metaArea := buffer.NewRect(metaX, area.Y+1, metaW, 1)
		f.Buffer.SetStringAligned(metaArea, meta, buffer.AlignLeft, p.Foreground, p.Background, cell.AttrDim)
	}

	// Body & Headers area
	bodyArea := buffer.NewRect(area.X, area.Y+3, area.Width, area.Height-3)
	if bodyArea.Height <= 0 {
		return
	}

	payloadArea := bodyArea
	if !h.loading && h.showHeaders && len(h.headers) > 0 && bodyArea.Height >= 8 {
		hdrBoxH := min(len(h.headers)+2, max(4, bodyArea.Height/3))
		headersArea := buffer.NewRect(bodyArea.X, bodyArea.Y, bodyArea.Width, hdrBoxH)
		payloadArea = buffer.NewRect(bodyArea.X, bodyArea.Y+hdrBoxH, bodyArea.Width, bodyArea.Height-hdrBoxH)

		hdrBox := style.NewStyle().
			Border(curTheme.Borders.Border).
			BorderForeground(p.Secondary).
			Title(" Response Headers ")
		hdrBox.Draw(f.Buffer, headersArea, "")

		hdrInner := headersArea.Inset(1, 1)
		if !hdrInner.IsEmpty() {
			keys := make([]string, 0, len(h.headers))
			for k := range h.headers {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for i := 0; i < hdrInner.Height && i < len(keys); i++ {
				k := keys[i]
				val := strings.Join(h.headers[k], ", ")
				line := fmt.Sprintf("%s: %s", k, val)
				lineRect := buffer.NewRect(hdrInner.X+1, hdrInner.Y+i, max(0, hdrInner.Width-2), 1)
				f.Buffer.SetStringAligned(lineRect, line, buffer.AlignLeft, p.Foreground, cell.DefaultColor(), cell.AttrNone)
			}
		}
	}

	if payloadArea.Height <= 0 {
		return
	}

	box := style.NewStyle().
		Border(curTheme.Borders.Border).
		BorderForeground(p.Secondary).
		Title(" Response Payload ")
	box.Draw(f.Buffer, payloadArea, "")

	inner := payloadArea.Inset(1, 1)
	if inner.IsEmpty() {
		return
	}

	if h.loading {
		f.Buffer.SetString(inner.X+2, inner.Y+2, "Sending HTTP request and awaiting response... (Esc to cancel)", p.Accent, cell.DefaultColor(), cell.AttrItalic)
		return
	}

	startScroll := max(0, h.scroll)
	for i := 0; i < inner.Height; i++ {
		idx := startScroll + i
		if idx >= len(h.lines) {
			break
		}
		lineNum := fmt.Sprintf("%4d │ ", idx+1)
		lineNumW := buffer.StringWidth(lineNum)
		f.Buffer.SetString(inner.X+1, inner.Y+i, lineNum, p.Secondary, cell.DefaultColor(), cell.AttrDim)

		lineContent := h.lines[idx]
		contentX := inner.X + 1 + lineNumW
		maxW := inner.Right() - contentX
		if maxW > 0 {
			lineArea := buffer.NewRect(contentX, inner.Y+i, maxW, 1)
			f.Buffer.SetStringAligned(lineArea, lineContent, buffer.AlignLeft, p.Foreground, cell.DefaultColor(), 0)
		}
	}
}
