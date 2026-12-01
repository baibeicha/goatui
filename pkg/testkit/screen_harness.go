package testkit

import (
	"strings"
	"sync"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/terminal"
)

// ScreenHarness wraps a virtual terminal emulator to capture, decode, and
// assert against rendered ANSI terminal output in headless tests.
type ScreenHarness struct {
	mu sync.Mutex
	vt *terminal.VTerm
}

// NewScreenHarness creates a new ScreenHarness with the given dimensions.
func NewScreenHarness(width, height int) *ScreenHarness {
	return &ScreenHarness{
		vt: terminal.NewVTerm(width, height),
	}
}

// Feed writes raw ANSI/terminal byte output into the virtual terminal screen.
func (h *ScreenHarness) Feed(data []byte) {
	if len(data) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	_, _ = h.vt.Write(data)
}

// FeedFrom consumes all pending output bytes from drv, clears drv's output
// buffer, and feeds those bytes into the virtual terminal screen.
func (h *ScreenHarness) FeedFrom(drv *MockDriver) {
	if drv == nil {
		return
	}
	data := drv.OutBytes()
	if len(data) == 0 {
		return
	}
	drv.ClearOut()
	h.Feed(data)
}

// Lines returns the current visible screen content as plaintext lines,
// collapsing wide-character spacer cells and trimming trailing spaces.
func (h *ScreenHarness) Lines() []string {
	h.mu.Lock()
	defer h.mu.Unlock()

	lines := make([]string, len(h.vt.Screen))
	for y, row := range h.vt.Screen {
		var sb strings.Builder
		sb.Grow(len(row))
		for x := 0; x < len(row); x++ {
			r := row[x].Char
			if r == 0 {
				sb.WriteByte(' ')
				continue
			}
			sb.WriteRune(r)
			if w := buffer.RuneWidth(r); w > 1 {
				for step := 1; step < w && x+1 < len(row); step++ {
					next := row[x+1].Char
					if next == 0 || next == ' ' {
						x++
					} else {
						break
					}
				}
			}
		}
		lines[y] = strings.TrimRight(sb.String(), " ")
	}
	return lines
}

// Line returns the plaintext content of row y, or "" if y is out of bounds.
func (h *ScreenHarness) Line(y int) string {
	lines := h.Lines()
	if y < 0 || y >= len(lines) {
		return ""
	}
	return lines[y]
}

// String returns the full visible screen content joined by newlines.
func (h *ScreenHarness) String() string {
	return strings.Join(h.Lines(), "\n")
}

// Contains reports whether the current screen content contains substr.
func (h *ScreenHarness) Contains(substr string) bool {
	return strings.Contains(h.String(), substr)
}

// AssertContains fails the test if the current screen content does not contain substr.
func (h *ScreenHarness) AssertContains(t testing.TB, substr string) {
	t.Helper()
	if !h.Contains(substr) {
		t.Errorf("expected screen to contain %q\nscreen:\n%s", substr, h.String())
	}
}

// Reset clears the virtual terminal screen and scrollback state.
func (h *ScreenHarness) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.vt.Clear()
}

// VTerm returns the underlying virtual terminal for low-level cell or cursor inspection.
func (h *ScreenHarness) VTerm() *terminal.VTerm {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.vt
}

// Cell returns the VTCell at (x, y) and whether the coordinates are within bounds.
func (h *ScreenHarness) Cell(x, y int) (terminal.VTCell, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if y < 0 || y >= len(h.vt.Screen) || x < 0 || x >= len(h.vt.Screen[y]) {
		return terminal.VTCell{}, false
	}
	return h.vt.Screen[y][x], true
}
