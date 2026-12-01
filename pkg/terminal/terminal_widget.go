package terminal

import (
	"io"
	"sync"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
)

// TerminalWidget wraps a VTerm and an optional PTYSession as a renderable,
// focusable UI widget supporting keyboard forwarding, mouse-wheel scrollback,
// resize propagation, and cursor positioning.
type TerminalWidget struct {
	mu         sync.Mutex
	vterm      *VTerm
	pty        PTYSession
	focused    bool
	defFg      cell.Color
	defBg      cell.Color
	scrollStep int
	lastArea   buffer.Rect
	onDirty    func()
	onExit     func(error)

	stopRead chan struct{}
	readDone chan struct{}
}

// NewTerminalWidget creates a TerminalWidget initialized with the given grid size.
func NewTerminalWidget(cols, rows int) *TerminalWidget {
	return &TerminalWidget{
		vterm:      NewVTerm(cols, rows),
		defFg:      cell.DefaultColor(),
		defBg:      cell.DefaultColor(),
		scrollStep: 3,
	}
}

// VTerm returns the underlying virtual terminal emulator.
func (w *TerminalWidget) VTerm() *VTerm {
	return w.vterm
}

// Focus marks the terminal widget as focused.
func (w *TerminalWidget) Focus() *TerminalWidget {
	w.mu.Lock()
	w.focused = true
	w.mu.Unlock()
	return w
}

// Blur marks the terminal widget as unfocused.
func (w *TerminalWidget) Blur() *TerminalWidget {
	w.mu.Lock()
	w.focused = false
	w.mu.Unlock()
	return w
}

// Focused reports whether the terminal widget currently holds focus.
func (w *TerminalWidget) Focused() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.focused
}

// SetDefaultColors configures the default foreground and background colors used by Draw.
func (w *TerminalWidget) SetDefaultColors(fg, bg cell.Color) *TerminalWidget {
	w.mu.Lock()
	w.defFg = fg
	w.defBg = bg
	w.mu.Unlock()
	return w
}

// SetScrollStep configures how many lines each mouse-wheel tick scrolls.
func (w *TerminalWidget) SetScrollStep(lines int) *TerminalWidget {
	if lines < 1 {
		lines = 1
	}
	w.mu.Lock()
	w.scrollStep = lines
	w.mu.Unlock()
	return w
}

// SetOnDirty registers an optional callback invoked when new terminal output is processed.
func (w *TerminalWidget) SetOnDirty(fn func()) *TerminalWidget {
	w.mu.Lock()
	w.onDirty = fn
	w.mu.Unlock()
	return w
}

// SetOnExit registers an optional callback invoked when an attached PTY reader terminates.
func (w *TerminalWidget) SetOnExit(fn func(error)) *TerminalWidget {
	w.mu.Lock()
	w.onExit = fn
	w.mu.Unlock()
	return w
}

// PTY returns the currently attached PTYSession, if any.
func (w *TerminalWidget) PTY() PTYSession {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pty
}

// SetPTY attaches or clears a PTYSession without starting a background reader goroutine.
func (w *TerminalWidget) SetPTY(session PTYSession) {
	w.stopReaderLocked(false)
	w.mu.Lock()
	w.pty = session
	w.mu.Unlock()
}

// AttachPTY attaches a PTYSession and starts a background reader loop forwarding output to VTerm.
func (w *TerminalWidget) AttachPTY(session PTYSession) {
	w.stopReaderLocked(false)

	w.mu.Lock()
	w.pty = session
	if session == nil {
		w.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	w.stopRead = stopCh
	w.readDone = doneCh
	w.mu.Unlock()

	go w.readLoop(session, stopCh, doneCh)
}

// StartShell spawns a platform shell via StartShell and attaches it to the widget.
func (w *TerminalWidget) StartShell(cwd string, cols, rows int) error {
	if cols < 1 || rows < 1 {
		cols, rows = w.vterm.Size()
	} else {
		w.vterm.Resize(cols, rows)
	}
	session, err := StartShell(cwd, cols, rows)
	if err != nil {
		return err
	}
	w.AttachPTY(session)
	return nil
}

func (w *TerminalWidget) readLoop(session PTYSession, stopCh <-chan struct{}, doneCh chan<- struct{}) {
	defer close(doneCh)
	buf := make([]byte, 4096)
	for {
		select {
		case <-stopCh:
			return
		default:
		}

		n, err := session.Read(buf)
		if n > 0 {
			_, _ = w.vterm.Write(buf[:n])
			w.mu.Lock()
			onDirty := w.onDirty
			w.mu.Unlock()
			if onDirty != nil {
				onDirty()
			}
		}
		if err != nil {
			w.mu.Lock()
			onExit := w.onExit
			w.mu.Unlock()
			if onExit != nil && err != io.EOF {
				onExit(err)
			} else if onExit != nil {
				onExit(nil)
			}
			return
		}
	}
}

func (w *TerminalWidget) stopReaderLocked(closeSession bool) error {
	w.mu.Lock()
	stopCh := w.stopRead
	doneCh := w.readDone
	pty := w.pty
	w.stopRead = nil
	w.readDone = nil
	if closeSession {
		w.pty = nil
	}
	w.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	var closeErr error
	if closeSession && pty != nil {
		closeErr = pty.Close()
	}
	if doneCh != nil && (closeSession || pty == nil) {
		<-doneCh
	}
	return closeErr
}

// Close closes any attached PTYSession and waits for its reader goroutine to exit.
func (w *TerminalWidget) Close() error {
	return w.stopReaderLocked(true)
}

// Write feeds raw ANSI/VT bytes directly into the underlying VTerm.
func (w *TerminalWidget) Write(p []byte) (int, error) {
	n, err := w.vterm.Write(p)
	w.mu.Lock()
	onDirty := w.onDirty
	w.mu.Unlock()
	if n > 0 && onDirty != nil {
		onDirty()
	}
	return n, err
}

// Resize updates the VTerm grid and propagates the new dimensions to any attached PTYSession.
func (w *TerminalWidget) Resize(cols, rows int) error {
	if cols < 1 || rows < 1 {
		return nil
	}
	w.vterm.Resize(cols, rows)

	w.mu.Lock()
	pty := w.pty
	w.mu.Unlock()
	if pty != nil {
		return pty.Resize(cols, rows)
	}
	return nil
}

// HandleKey translates a key event with KeyToVT and forwards it to the attached PTYSession.
// Returns true if the widget is focused and successfully forwarded non-empty VT bytes.
func (w *TerminalWidget) HandleKey(k input.Key) bool {
	w.mu.Lock()
	focused := w.focused
	pty := w.pty
	w.mu.Unlock()

	if !focused {
		return false
	}
	seq := KeyToVT(k)
	if len(seq) == 0 {
		return false
	}

	if off := w.vterm.GetScrollOffset(); off > 0 {
		w.vterm.Scroll(-off)
	}

	if pty == nil {
		return false
	}
	_, err := pty.Write(seq)
	return err == nil
}

// Scroll adjusts the scrollback offset (positive scrolls up into history, negative scrolls down).
func (w *TerminalWidget) Scroll(delta int) {
	w.vterm.Scroll(delta)
}

// ScrollOffset returns the current scrollback offset in lines.
func (w *TerminalWidget) ScrollOffset() int {
	return w.vterm.GetScrollOffset()
}

// ScrollToBottom resets the scrollback view to the live terminal screen.
func (w *TerminalWidget) ScrollToBottom() {
	if off := w.vterm.GetScrollOffset(); off > 0 {
		w.vterm.Scroll(-off)
	}
}

// HandleMouse handles focus-on-click and mouse-wheel scrollback events within area.
func (w *TerminalWidget) HandleMouse(m input.Mouse, area buffer.Rect) bool {
	if !area.IsEmpty() && !area.Contains(m.X, m.Y) {
		return false
	}

	w.mu.Lock()
	step := w.scrollStep
	w.mu.Unlock()
	if step < 1 {
		step = 1
	}

	switch m.Button {
	case input.MouseWheelUp:
		w.vterm.Scroll(step)
		return true
	case input.MouseWheelDown:
		w.vterm.Scroll(-step)
		return true
	case input.MouseLeft:
		if m.Action == input.MousePress {
			w.Focus()
			return true
		}
	}
	return false
}

// Draw renders the virtual terminal into buf within area, resizing the terminal if area changed.
func (w *TerminalWidget) Draw(buf *buffer.Buffer, area buffer.Rect) {
	if buf == nil || area.Width <= 0 || area.Height <= 0 {
		return
	}

	cols, rows := w.vterm.Size()
	if cols != area.Width || rows != area.Height {
		_ = w.Resize(area.Width, area.Height)
	}

	w.mu.Lock()
	w.lastArea = area
	defFg := w.defFg
	defBg := w.defBg
	focused := w.focused
	w.mu.Unlock()

	w.vterm.Render(buf, area.X, area.Y, area.Width, area.Height, defFg, defBg, focused)
}

// CursorPosition returns the widget-relative cursor coordinates and whether the cursor is visible.
func (w *TerminalWidget) CursorPosition() (x, y int, visible bool) {
	cx, cy, vis := w.vterm.Cursor()
	cols, rows := w.vterm.Size()
	if cx < 0 {
		cx = 0
	} else if cx >= cols {
		cx = cols - 1
	}
	if cy < 0 {
		cy = 0
	} else if cy >= rows {
		cy = rows - 1
	}
	return cx, cy, vis && w.vterm.GetScrollOffset() == 0
}

// ScreenCursorPosition returns the buffer-absolute cursor coordinates within area and whether
// the cursor should be displayed (focused, visible, and at the live bottom of scrollback).
func (w *TerminalWidget) ScreenCursorPosition(area buffer.Rect) (x, y int, visible bool) {
	cx, cy, vis := w.CursorPosition()
	sx := area.X + cx
	sy := area.Y + cy
	return sx, sy, vis && w.Focused() && area.Contains(sx, sy)
}
