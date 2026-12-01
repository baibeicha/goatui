package terminal

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
)

type mockPTYSession struct {
	mu      sync.Mutex
	written bytes.Buffer
	resizes [][2]int
	closed  bool
	readCh  chan []byte
	closeCh chan struct{}
}

func newMockPTYSession() *mockPTYSession {
	return &mockPTYSession{
		readCh:  make(chan []byte, 8),
		closeCh: make(chan struct{}),
	}
}

func (m *mockPTYSession) Read(b []byte) (int, error) {
	select {
	case data, ok := <-m.readCh:
		if !ok {
			return 0, io.EOF
		}
		n := copy(b, data)
		return n, nil
	case <-m.closeCh:
		return 0, io.EOF
	}
}

func (m *mockPTYSession) Write(b []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return 0, io.ErrClosedPipe
	}
	return m.written.Write(b)
}

func (m *mockPTYSession) Resize(cols, rows int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resizes = append(m.resizes, [2]int{cols, rows})
	return nil
}

func (m *mockPTYSession) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.closed = true
		close(m.closeCh)
	}
	return nil
}

func (m *mockPTYSession) Wait() (*os.ProcessState, error) { return nil, nil }
func (m *mockPTYSession) Process() *os.Process             { return nil }

func (m *mockPTYSession) WrittenString() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.written.String()
}

func (m *mockPTYSession) Resizes() [][2]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([][2]int, len(m.resizes))
	copy(cp, m.resizes)
	return cp
}

func TestTerminalWidget_FocusDrawAndCursor(t *testing.T) {
	tw := NewTerminalWidget(20, 5)
	if tw.Focused() {
		t.Fatal("expected new TerminalWidget to be unfocused")
	}

	tw.Focus()
	if !tw.Focused() {
		t.Fatal("expected Focused() == true after Focus()")
	}

	_, _ = tw.Write([]byte("Hello\r\nWorld"))
	buf := buffer.NewBuffer(30, 10)
	area := buffer.NewRect(3, 2, 20, 5)
	tw.Draw(buf, area)

	if buf.Cell(3, 2).Rune != 'H' || buf.Cell(7, 2).Rune != 'o' {
		t.Fatalf("expected 'Hello' rendered at offset (3,2)")
	}
	if buf.Cell(3, 3).Rune != 'W' || buf.Cell(7, 3).Rune != 'd' {
		t.Fatalf("expected 'World' rendered at offset (3,3)")
	}

	cx, cy, vis := tw.CursorPosition()
	if cx != 5 || cy != 1 || !vis {
		t.Fatalf("expected widget cursor (5, 1, true), got (%d, %d, %v)", cx, cy, vis)
	}
	sx, sy, svis := tw.ScreenCursorPosition(area)
	if sx != 8 || sy != 3 || !svis {
		t.Fatalf("expected screen cursor (8, 3, true), got (%d, %d, %v)", sx, sy, svis)
	}

	tw.Blur()
	if tw.Focused() {
		t.Fatal("expected Focused() == false after Blur()")
	}
	_, _, svis = tw.ScreenCursorPosition(area)
	if svis {
		t.Fatal("expected screen cursor hidden when unfocused")
	}
}

func TestTerminalWidget_KeyForwardingAndResize(t *testing.T) {
	tw := NewTerminalWidget(20, 5)
	pty := newMockPTYSession()
	tw.SetPTY(pty)

	// Unfocused ignores keys
	if tw.HandleKey(input.Key{Type: input.KeyEnter}) {
		t.Fatal("expected HandleKey to return false when unfocused")
	}
	if pty.WrittenString() != "" {
		t.Fatalf("expected no PTY writes while unfocused, got %q", pty.WrittenString())
	}

	tw.Focus()
	if !tw.HandleKey(input.Key{Type: input.KeyRune, Rune: 'a'}) {
		t.Fatal("expected HandleKey to return true for 'a'")
	}
	if !tw.HandleKey(input.Key{Type: input.KeyUp}) {
		t.Fatal("expected HandleKey to return true for KeyUp")
	}
	if !tw.HandleKey(input.Key{Type: input.KeyEnter}) {
		t.Fatal("expected HandleKey to return true for KeyEnter")
	}
	if got := pty.WrittenString(); got != "a\x1b[A\r" {
		t.Fatalf("expected PTY writes %q, got %q", "a\x1b[A\r", got)
	}

	// Draw with different area triggers Resize propagation to VTerm and PTY
	buf := buffer.NewBuffer(40, 12)
	tw.Draw(buf, buffer.NewRect(0, 0, 30, 8))
	cols, rows := tw.VTerm().Size()
	if cols != 30 || rows != 8 {
		t.Fatalf("expected VTerm resized to 30x8, got %dx%d", cols, rows)
	}
	resizes := pty.Resizes()
	if len(resizes) != 1 || resizes[0] != [2]int{30, 8} {
		t.Fatalf("expected PTY resize [30 8], got %v", resizes)
	}
}

func TestTerminalWidget_MouseWheelAndClick(t *testing.T) {
	tw := NewTerminalWidget(20, 5).SetScrollStep(2)
	for i := 0; i < 15; i++ {
		_, _ = tw.Write([]byte("line\r\n"))
	}

	area := buffer.NewRect(5, 5, 20, 5)

	// Outside area ignored
	if tw.HandleMouse(input.Mouse{X: 0, Y: 0, Button: input.MouseWheelUp}, area) {
		t.Fatal("expected outside mouse event to return false")
	}

	// Wheel up scrolls into history
	if !tw.HandleMouse(input.Mouse{X: 10, Y: 7, Button: input.MouseWheelUp}, area) {
		t.Fatal("expected MouseWheelUp inside area to return true")
	}
	if tw.ScrollOffset() != 2 {
		t.Fatalf("expected ScrollOffset 2, got %d", tw.ScrollOffset())
	}

	// Wheel down scrolls back toward bottom
	if !tw.HandleMouse(input.Mouse{X: 10, Y: 7, Button: input.MouseWheelDown}, area) {
		t.Fatal("expected MouseWheelDown inside area to return true")
	}
	if tw.ScrollOffset() != 0 {
		t.Fatalf("expected ScrollOffset 0, got %d", tw.ScrollOffset())
	}

	// Left click focuses widget
	if !tw.HandleMouse(input.Mouse{X: 10, Y: 7, Button: input.MouseLeft, Action: input.MousePress}, area) {
		t.Fatal("expected MouseLeft press inside area to return true")
	}
	if !tw.Focused() {
		t.Fatal("expected widget focused after left click")
	}
}

func TestTerminalWidget_AttachPTY_ReadLoopAndClose(t *testing.T) {
	tw := NewTerminalWidget(30, 5)
	dirtyCh := make(chan struct{}, 4)
	tw.SetOnDirty(func() {
		select {
		case dirtyCh <- struct{}{}:
		default:
		}
	})

	pty := newMockPTYSession()
	tw.AttachPTY(pty)
	pty.readCh <- []byte("from-pty-output\r\n")

	select {
	case <-dirtyCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for PTY output notification")
	}

	lines := tw.VTerm().ContentLines()
	if !strings.HasPrefix(lines[0], "from-pty-output") {
		t.Fatalf("expected 'from-pty-output' on line 0, got %q", lines[0])
	}

	if err := tw.Close(); err != nil {
		t.Fatalf("unexpected error on Close: %v", err)
	}
}

func TestTerminalWidget_SetDefaultColors(t *testing.T) {
	tw := NewTerminalWidget(10, 2)
	fg := cell.RGB(10, 20, 30)
	bg := cell.RGB(40, 50, 60)
	tw.SetDefaultColors(fg, bg)
	_, _ = tw.Write([]byte("Hi"))

	buf := buffer.NewBuffer(10, 2)
	tw.Draw(buf, buffer.NewRect(0, 0, 10, 2))
	got := buf.Cell(0, 0)
	if got.Rune != 'H' {
		t.Fatalf("expected 'H', got %q", got.Rune)
	}
	if got.FgType != fg.Type || got.Fg != fg.Value || got.BgType != bg.Type || got.Bg != bg.Value {
		t.Fatalf("expected default colors applied, got cell %+v", got)
	}
}
