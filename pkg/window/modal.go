package window

import (
	"strings"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
)

// Modal extends Screen with geometry bounds and backdrop dimming control.
type Modal interface {
	Screen
	Bounds(area buffer.Rect) buffer.Rect
	BackdropDim() bool
}

// CloseModalMsg is a command message that requests closing the active modal.
type CloseModalMsg struct{}

// CloseModal returns a command to dismiss the active modal.
func CloseModal() tea.Msg {
	return CloseModalMsg{}
}

// ShowModalMsg is a command message that requests opening a modal.
type ShowModalMsg struct {
	Modal Modal
}

// ShowModal returns a command to display a modal dialog.
func ShowModal(m Modal) tea.Cmd {
	return func() tea.Msg {
		return ShowModalMsg{Modal: m}
	}
}

// AlertModal creates a simple alert dialog with an OK button.
func AlertModal(title, message string, onDismiss func() tea.Cmd) Modal {
	return &alertModalImpl{
		title:     title,
		message:   message,
		onDismiss: onDismiss,
	}
}

type alertModalImpl struct {
	BaseScreen
	title     string
	message   string
	onDismiss func() tea.Cmd
	btnBounds buffer.Rect
}

func modalCloseCmd(cb func() tea.Cmd) tea.Cmd {
	closeCmd := func() tea.Msg { return CloseModalMsg{} }
	if cb != nil {
		if followUp := cb(); followUp != nil {
			return tea.Sequence(closeCmd, followUp)
		}
	}
	return closeCmd
}

type modalLayout struct {
	bounds buffer.Rect
	inner  buffer.Rect
	lines  []string
	btnY   int
}

func wrapModalLines(rawLines []string, maxW int) []string {
	if maxW <= 0 {
		return rawLines
	}
	var out []string
	for _, raw := range rawLines {
		if buffer.StringWidth(raw) <= maxW {
			out = append(out, raw)
			continue
		}
		var cur strings.Builder
		curW := 0
		for _, word := range strings.Fields(raw) {
			wordW := buffer.StringWidth(word)
			if curW == 0 {
				if wordW <= maxW {
					cur.WriteString(word)
					curW = wordW
					continue
				}
			} else if curW+1+wordW <= maxW {
				cur.WriteByte(' ')
				cur.WriteString(word)
				curW += 1 + wordW
				continue
			} else {
				out = append(out, cur.String())
				cur.Reset()
				curW = 0
				if wordW <= maxW {
					cur.WriteString(word)
					curW = wordW
					continue
				}
			}
			// Word itself is wider than maxW: split by runes
			for _, r := range word {
				rw := buffer.RuneWidth(r)
				if curW > 0 && curW+rw > maxW {
					out = append(out, cur.String())
					cur.Reset()
					curW = 0
				}
				cur.WriteRune(r)
				curW += rw
			}
		}
		if curW > 0 || cur.Len() > 0 {
			out = append(out, cur.String())
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func computeModalLayout(area buffer.Rect, minW int, title, message string) modalLayout {
	rawLines := strings.Split(message, "\n")
	maxW := buffer.StringWidth(title)
	for _, l := range rawLines {
		if lw := buffer.StringWidth(l); lw > maxW {
			maxW = lw
		}
	}
	w := max(minW, maxW+6)
	w = min(w, max(10, area.Width-4))

	textMaxW := max(1, w-4)
	lines := wrapModalLines(rawLines, textMaxW)

	h := len(lines) + 6
	h = min(h, max(5, area.Height-2))
	x := area.X + max(0, (area.Width-w)/2)
	y := area.Y + max(0, (area.Height-h)/2)
	b := buffer.NewRect(x, y, w, h)
	inner := b.Inset(1, 1)

	var visibleLines []string
	btnY := inner.Y
	if !inner.IsEmpty() {
		maxLines := max(1, inner.Height-4)
		visibleLines = lines
		if len(visibleLines) > maxLines {
			visibleLines = visibleLines[:maxLines]
		}
		btnY = min(inner.Bottom()-1, inner.Y+2+len(visibleLines)+1)
	}

	return modalLayout{
		bounds: b,
		inner:  inner,
		lines:  visibleLines,
		btnY:   btnY,
	}
}

func (a *alertModalImpl) Bounds(area buffer.Rect) buffer.Rect {
	layout := computeModalLayout(area, 44, a.title, a.message)
	if !layout.inner.IsEmpty() {
		a.btnBounds = buffer.NewRect(layout.inner.X+max(0, (layout.inner.Width-10)/2), layout.btnY, 10, 1)
	}
	return layout.bounds
}

func (a *alertModalImpl) BackdropDim() bool {
	return true
}

func (a *alertModalImpl) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Key.Type {
		case input.KeyEnter, input.KeyEsc, input.KeySpace:
			return a, modalCloseCmd(a.onDismiss)
		}
	case tea.HitMsg:
		if msg.IsLeftClick() && msg.ID() == "btn-alert-ok" {
			return a, modalCloseCmd(a.onDismiss)
		}
	case tea.MouseMsg:
		if msg.Action == input.MousePress && msg.Button == input.MouseLeft {
			if !a.btnBounds.IsEmpty() && a.btnBounds.Contains(msg.X, msg.Y) {
				return a, modalCloseCmd(a.onDismiss)
			}
		}
	}
	return a, nil
}

func (a *alertModalImpl) View(f *tea.Frame) {
	layout := computeModalLayout(f.Area(), 44, a.title, a.message)
	bounds := layout.bounds
	if bounds.IsEmpty() {
		return
	}

	// Box border and solid opaque background
	st := style.NewStyle().
		Border(style.BorderRounded).
		BorderForeground(cell.ColorHex("#00D2FF")).
		Background(cell.Color256(234))
	st.Draw(f.Buffer, bounds, "")

	inner := layout.inner
	if inner.IsEmpty() {
		return
	}

	// Title
	titleX := inner.X + max(0, (inner.Width-buffer.StringWidth(a.title))/2)
	f.Buffer.SetString(titleX, inner.Y, a.title, cell.ColorHex("#00FFAA"), cell.DefaultColor(), cell.AttrBold)

	// Message lines
	for i, line := range layout.lines {
		lineY := inner.Y + 2 + i
		if lineY >= layout.btnY {
			break
		}
		f.Buffer.SetString(inner.X+1, lineY, line, cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	}

	// OK Button
	btnArea := buffer.NewRect(inner.X+max(0, (inner.Width-10)/2), layout.btnY, 10, 1)
	a.btnBounds = btnArea
	btnStyle := style.NewStyle().
		Bold(true).
		Foreground(cell.ColorHex("#000000")).
		Background(cell.ColorHex("#00D2FF")).
		AlignCenter()
	btnStyle.Draw(f.Buffer, btnArea, "[ OK ]")
	f.RegisterHit("btn-alert-ok", btnArea, 10, nil)
}

// ConfirmModal creates a dialog with Confirm and Cancel buttons.
func ConfirmModal(title, message string, onConfirm, onCancel func() tea.Cmd) Modal {
	return &confirmModalImpl{
		title:     title,
		message:   message,
		onConfirm: onConfirm,
		onCancel:  onCancel,
		focused:   0, // 0: Confirm, 1: Cancel
	}
}

type confirmModalImpl struct {
	BaseScreen
	title          string
	message        string
	onConfirm      func() tea.Cmd
	onCancel       func() tea.Cmd
	focused        int
	confirmBtnArea buffer.Rect
	cancelBtnArea  buffer.Rect
}

func (c *confirmModalImpl) Bounds(area buffer.Rect) buffer.Rect {
	layout := computeModalLayout(area, 48, c.title, c.message)
	if !layout.inner.IsEmpty() {
		btnW := 12
		totalBtnW := btnW*2 + 4
		startX := layout.inner.X + max(0, (layout.inner.Width-totalBtnW)/2)
		c.confirmBtnArea = buffer.NewRect(startX, layout.btnY, btnW, 1)
		c.cancelBtnArea = buffer.NewRect(startX+btnW+4, layout.btnY, btnW, 1)
	}
	return layout.bounds
}

func (c *confirmModalImpl) BackdropDim() bool {
	return true
}

func (c *confirmModalImpl) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Key.Type {
		case input.KeyTab, input.KeyBacktab, input.KeyLeft, input.KeyRight:
			c.focused = 1 - c.focused
		case input.KeyEsc:
			return c, modalCloseCmd(c.onCancel)
		case input.KeyEnter, input.KeySpace:
			if c.focused == 0 {
				return c, modalCloseCmd(c.onConfirm)
			}
			return c, modalCloseCmd(c.onCancel)
		}
	case tea.HitMsg:
		if msg.IsLeftClick() {
			switch msg.ID() {
			case "btn-confirm":
				return c, modalCloseCmd(c.onConfirm)
			case "btn-cancel":
				return c, modalCloseCmd(c.onCancel)
			}
		}
	case tea.MouseMsg:
		if msg.Action == input.MousePress && msg.Button == input.MouseLeft {
			if !c.confirmBtnArea.IsEmpty() && c.confirmBtnArea.Contains(msg.X, msg.Y) {
				return c, modalCloseCmd(c.onConfirm)
			}
			if !c.cancelBtnArea.IsEmpty() && c.cancelBtnArea.Contains(msg.X, msg.Y) {
				return c, modalCloseCmd(c.onCancel)
			}
		}
	}
	return c, nil
}

func (c *confirmModalImpl) View(f *tea.Frame) {
	layout := computeModalLayout(f.Area(), 48, c.title, c.message)
	bounds := layout.bounds
	if bounds.IsEmpty() {
		return
	}

	st := style.NewStyle().
		Border(style.BorderRounded).
		BorderForeground(cell.ColorHex("#FF007F")).
		Background(cell.Color256(234))
	st.Draw(f.Buffer, bounds, "")

	inner := layout.inner
	if inner.IsEmpty() {
		return
	}

	// Title
	titleX := inner.X + max(0, (inner.Width-buffer.StringWidth(c.title))/2)
	f.Buffer.SetString(titleX, inner.Y, c.title, cell.ColorHex("#FF5555"), cell.DefaultColor(), cell.AttrBold)

	// Message lines
	for i, line := range layout.lines {
		lineY := inner.Y + 2 + i
		if lineY >= layout.btnY {
			break
		}
		f.Buffer.SetString(inner.X+1, lineY, line, cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	}

	// Buttons
	btnW := 12
	totalBtnW := btnW*2 + 4
	startX := inner.X + max(0, (inner.Width-totalBtnW)/2)
	btnY := layout.btnY

	// Confirm button
	confirmArea := buffer.NewRect(startX, btnY, btnW, 1)
	c.confirmBtnArea = confirmArea
	cStyle := style.NewStyle().AlignCenter()
	if c.focused == 0 {
		cStyle = cStyle.Bold(true).Foreground(cell.ColorHex("#000000")).Background(cell.ColorHex("#FF5555"))
	} else {
		cStyle = cStyle.Foreground(cell.ColorHex("#FF5555")).Background(cell.Color256(235))
	}
	cStyle.Draw(f.Buffer, confirmArea, "[ Confirm ]")
	f.RegisterHit("btn-confirm", confirmArea, 10, nil)

	// Cancel button
	cancelArea := buffer.NewRect(startX+btnW+4, btnY, btnW, 1)
	c.cancelBtnArea = cancelArea
	cancelStyle := style.NewStyle().AlignCenter()
	if c.focused == 1 {
		cancelStyle = cancelStyle.Bold(true).Foreground(cell.ColorHex("#000000")).Background(cell.ColorHex("#AAAAAA"))
	} else {
		cancelStyle = cancelStyle.Foreground(cell.ColorHex("#AAAAAA")).Background(cell.Color256(235))
	}
	cancelStyle.Draw(f.Buffer, cancelArea, "[ Cancel ]")
	f.RegisterHit("btn-cancel", cancelArea, 10, nil)
}
