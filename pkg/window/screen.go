package window

import (
	"fmt"
	"strings"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/router"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
)

// ToggleRoleMsg requests toggling between Admin and Guest role globally.
type ToggleRoleMsg struct{}

// ToggleRole returns a command to toggle user role.
func ToggleRole() tea.Msg {
	return ToggleRoleMsg{}
}

// Screen defines the complete contract and lifecycle for a fullscreen scene or page.
type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Screen, tea.Cmd)
	View(f *tea.Frame)

	// Lifecycle hooks
	OnMount(ctx *router.RouteContext)
	OnPause()
	OnResume()
	OnDestroy()
}

// Destroyer is an optional interface for screens to clean up resources.
type Destroyer interface {
	OnDestroy()
}

// BaseScreen provides default no-op implementations for all Screen lifecycle methods.
type BaseScreen struct{}

func (b *BaseScreen) Init() tea.Cmd {
	return nil
}

func (b *BaseScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	return b, nil
}

func (b *BaseScreen) View(f *tea.Frame) {}

func (b *BaseScreen) OnMount(ctx *router.RouteContext) {}

func (b *BaseScreen) OnPause() {}

func (b *BaseScreen) OnResume() {}

func (b *BaseScreen) OnDestroy() {}

// AccessDeniedScreen is displayed when route guards reject navigation.
type AccessDeniedScreen struct {
	BaseScreen
	Reason          string
	Path            string
	suggestedRoutes []string
}

// NewAccessDeniedScreen creates a 403 Access Denied screen.
func NewAccessDeniedScreen(reason, path string) *AccessDeniedScreen {
	return &AccessDeniedScreen{Reason: reason, Path: path}
}

// SetSuggestedRoutes configures optional fallback routes accessible via number keys '1'..'9'.
func (s *AccessDeniedScreen) SetSuggestedRoutes(routes ...string) *AccessDeniedScreen {
	s.suggestedRoutes = append([]string(nil), routes...)
	return s
}

func (s *AccessDeniedScreen) OnMount(ctx *router.RouteContext) {
	if ctx != nil && s.Path == "" {
		s.Path = ctx.Path
	}
}

func (s *AccessDeniedScreen) View(f *tea.Frame) {
	area := f.Area()
	if area.IsEmpty() {
		return
	}
	w := min(56, max(10, area.Width-4))
	h := min(9, max(4, area.Height-2))
	x := area.X + max(0, (area.Width-w)/2)
	y := area.Y + max(0, (area.Height-h)/2)
	boxArea := buffer.NewRect(x, y, w, h)

	st := style.NewStyle().
		Border(style.BorderRounded).
		BorderForeground(cell.ColorHex("#FF0055")).
		Background(cell.Color256(234)).
		Title(" 403 - Access Denied ")
	st.Draw(f.Buffer, boxArea, "")

	inner := boxArea.Inset(2, 1)
	if inner.IsEmpty() {
		return
	}

	prevClip := f.Buffer.ClipRect()
	var savedClip buffer.Rect
	hasPrevClip := prevClip != nil
	if hasPrevClip {
		savedClip = *prevClip
		f.Buffer.SetClip(inner.Intersection(savedClip))
	} else {
		f.Buffer.SetClip(inner)
	}
	defer func() {
		if hasPrevClip {
			f.Buffer.SetClip(savedClip)
		} else {
			f.Buffer.ResetClip()
		}
	}()

	if s.Reason != "" {
		f.Buffer.SetString(inner.X, inner.Y, s.Reason, cell.ColorHex("#FFB86C"), cell.Color256(234), cell.AttrNone)
	}
	if s.Path != "" {
		f.Buffer.SetString(inner.X, inner.Y+1, "Requested URL: "+s.Path, cell.ColorHex("#AAAAAA"), cell.Color256(234), cell.AttrNone)
	}

	f.Buffer.SetString(inner.X, inner.Y+3, "Quick Actions:", cell.ColorHex("#BD93F9"), cell.Color256(234), cell.AttrBold)
	f.Buffer.SetString(inner.X, inner.Y+4, " [T]   Elevate / Toggle Role", cell.ColorHex("#00FFAA"), cell.Color256(234), cell.AttrBold)

	navHint := " [Esc] Go back | [H] Home (/)"
	if len(s.suggestedRoutes) > 0 {
		var parts []string
		parts = append(parts, " [Esc] Go back")
		limit := min(9, len(s.suggestedRoutes))
		for i := 0; i < limit; i++ {
			parts = append(parts, fmt.Sprintf("[%d] %s", i+1, s.suggestedRoutes[i]))
		}
		navHint = strings.Join(parts, " | ")
	}
	f.Buffer.SetString(inner.X, inner.Y+5, navHint, cell.ColorHex("#6272A4"), cell.Color256(234), cell.AttrDim)
}

func (s *AccessDeniedScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Key.IsRelease() {
			return s, nil
		}
		switch msg.Key.Type {
		case input.KeyEsc:
			return s, func() tea.Msg { return PopMsg{} }
		case input.KeyRune:
			if msg.Key.HasCtrl() || msg.Key.HasAlt() {
				return s, nil
			}
			switch msg.Key.Rune {
			case 't', 'T':
				return s, func() tea.Msg { return ToggleRoleMsg{} }
			case 'h', 'H':
				return s, func() tea.Msg { return NavigateMsg{URL: "/"} }
			default:
				if msg.Key.Rune >= '1' && msg.Key.Rune <= '9' {
					idx := int(msg.Key.Rune - '1')
					if idx < len(s.suggestedRoutes) {
						target := s.suggestedRoutes[idx]
						return s, func() tea.Msg { return NavigateMsg{URL: target} }
					}
				}
			}
		}
	}
	return s, nil
}
