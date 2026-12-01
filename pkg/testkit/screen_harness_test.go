package testkit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/core/renderer"
)

type stubTB struct {
	testing.TB
	errors []string
}

func (s *stubTB) Helper() {}

func (s *stubTB) Errorf(format string, args ...any) {
	s.errors = append(s.errors, fmt.Sprintf(format, args...))
}

func TestScreenHarnessBasicAndBounds(t *testing.T) {
	h := NewScreenHarness(20, 4)

	h.Feed([]byte("Hello\r\nWorld"))

	lines := h.Lines()
	if len(lines) != 4 {
		t.Fatalf("expected 4 lines, got %d", len(lines))
	}
	if got := h.Line(0); got != "Hello" {
		t.Errorf("Line(0) = %q, want %q", got, "Hello")
	}
	if got := h.Line(1); got != "World" {
		t.Errorf("Line(1) = %q, want %q", got, "World")
	}
	if got := h.Line(-1); got != "" {
		t.Errorf("Line(-1) = %q, want empty string", got)
	}
	if got := h.Line(4); got != "" {
		t.Errorf("Line(4) = %q, want empty string", got)
	}

	if !h.Contains("Hello") || !h.Contains("World") || !h.Contains("Hello\nWorld") {
		t.Errorf("expected Contains to match screen lines, got:\n%s", h.String())
	}
	if h.Contains("Missing") {
		t.Errorf("expected Contains(\"Missing\") to be false")
	}

	h.AssertContains(t, "Hello")

	stub := &stubTB{}
	h.AssertContains(stub, "NotPresent")
	if len(stub.errors) != 1 {
		t.Errorf("expected AssertContains to record 1 error, got %d", len(stub.errors))
	}

	h.Reset()
	if h.Contains("Hello") || h.Contains("World") {
		t.Errorf("expected screen to be cleared after Reset, got:\n%s", h.String())
	}

	// Ensure Feed after Reset starts cleanly at top-left.
	h.Feed([]byte("Fresh"))
	if got := h.Line(0); got != "Fresh" {
		t.Errorf("Line(0) after Reset = %q, want %q", got, "Fresh")
	}

	if _, ok := h.Cell(-1, 0); ok {
		t.Errorf("expected Cell(-1, 0) to be out of bounds")
	}
	if _, ok := h.Cell(0, 10); ok {
		t.Errorf("expected Cell(0, 10) to be out of bounds")
	}
	if h.VTerm() == nil {
		t.Errorf("expected non-nil VTerm()")
	}
}

func TestScreenHarnessANSISGRParsing(t *testing.T) {
	h := NewScreenHarness(40, 5)

	// Move cursor to (col=3, row=2), apply bold + red fg + blue bg, write "Hi", reset,
	// then move to row 3 col 1 and apply TrueColor RGB fg/bg and italic + underline.
	seq := "\x1b[2;3H\x1b[1;31;44mHi\x1b[0m" +
		"\x1b[3;1H\x1b[3;4;38;2;12;34;56;48;2;78;90;123mRGB\x1b[0m" +
		"\x1b[4;1H\x1b[38;5;196mC256\x1b[0m"
	h.Feed([]byte(seq))

	if strings.Contains(h.String(), "\x1b") {
		t.Fatalf("raw escape characters leaked into screen string: %q", h.String())
	}

	if got := h.Line(1); got != "  Hi" {
		t.Errorf("Line(1) = %q, want %q", got, "  Hi")
	}
	if got := h.Line(2); got != "RGB" {
		t.Errorf("Line(2) = %q, want %q", got, "RGB")
	}
	if got := h.Line(3); got != "C256" {
		t.Errorf("Line(3) = %q, want %q", got, "C256")
	}

	c, ok := h.Cell(2, 1)
	if !ok {
		t.Fatalf("Cell(2, 1) out of bounds")
	}
	if c.Char != 'H' {
		t.Errorf("Cell(2, 1).Char = %q, want 'H'", c.Char)
	}
	if c.Fg.IsDefault() || c.Fg.R() <= c.Fg.G() || c.Fg.R() <= c.Fg.B() {
		t.Errorf("Cell(2, 1).Fg = %+v, expected red-dominant resolved color", c.Fg)
	}
	if c.Bg.IsDefault() || c.Bg.B() <= c.Bg.R() || c.Bg.B() <= c.Bg.G() {
		t.Errorf("Cell(2, 1).Bg = %+v, expected blue-dominant resolved color", c.Bg)
	}
	if !c.Attr.Has(cell.AttrBold) {
		t.Errorf("Cell(2, 1).Attr = %v, expected AttrBold", c.Attr)
	}

	rgbCell, ok := h.Cell(0, 2)
	if !ok {
		t.Fatalf("Cell(0, 2) out of bounds")
	}
	if rgbCell.Char != 'R' {
		t.Errorf("Cell(0, 2).Char = %q, want 'R'", rgbCell.Char)
	}
	if wantFg := cell.RGB(12, 34, 56); rgbCell.Fg != wantFg {
		t.Errorf("Cell(0, 2).Fg = %+v, want %+v", rgbCell.Fg, wantFg)
	}
	if wantBg := cell.RGB(78, 90, 123); rgbCell.Bg != wantBg {
		t.Errorf("Cell(0, 2).Bg = %+v, want %+v", rgbCell.Bg, wantBg)
	}
	if !rgbCell.Attr.Has(cell.AttrItalic) || !rgbCell.Attr.Has(cell.AttrUnderline) {
		t.Errorf("Cell(0, 2).Attr = %v, expected AttrItalic|AttrUnderline", rgbCell.Attr)
	}

	c256, ok := h.Cell(0, 3)
	if !ok {
		t.Fatalf("Cell(0, 3) out of bounds")
	}
	if want256 := cell.RGB(255, 0, 0); c256.Fg != want256 {
		t.Errorf("Cell(0, 3).Fg = %+v, want %+v", c256.Fg, want256)
	}

	// Test erase line sequence.
	h.Feed([]byte("\x1b[3;2H\x1b[K"))
	if got := h.Line(2); got != "R" {
		t.Errorf("Line(2) after EL = %q, want %q", got, "R")
	}
}

func TestScreenHarnessWideCharacters(t *testing.T) {
	h := NewScreenHarness(20, 4)

	h.Feed([]byte("A你好B\r\n🚀Launch\r\n你 好"))

	if got := h.Line(0); got != "A你好B" {
		t.Errorf("Line(0) = %q, want %q", got, "A你好B")
	}
	if got := h.Line(1); got != "🚀Launch" {
		t.Errorf("Line(1) = %q, want %q", got, "🚀Launch")
	}
	if got := h.Line(2); got != "你 好" {
		t.Errorf("Line(2) = %q, want %q", got, "你 好")
	}

	h.AssertContains(t, "A你好B")
	h.AssertContains(t, "🚀Launch")

	// Verify cursor advanced by 2 columns for each wide character:
	// Col 0: 'A', Col 1-2: '你', Col 3-4: '好', Col 5: 'B'
	cA, _ := h.Cell(0, 0)
	cNi, _ := h.Cell(1, 0)
	cHao, _ := h.Cell(3, 0)
	cB, _ := h.Cell(5, 0)
	if cA.Char != 'A' || cNi.Char != '你' || cHao.Char != '好' || cB.Char != 'B' {
		t.Errorf("unexpected wide cell layout: (0)=%q (1)=%q (3)=%q (5)=%q", cA.Char, cNi.Char, cHao.Char, cB.Char)
	}
}

func TestScreenHarnessWithMockDriverAndRenderer(t *testing.T) {
	const w, h = 40, 6
	drv := NewMockDriver(w, h)
	r := renderer.NewRenderer(w, h)
	harness := NewScreenHarness(w, h)

	// Nil / empty driver guards should be safe no-ops.
	harness.Feed(nil)
	harness.FeedFrom(nil)
	harness.FeedFrom(drv)

	// Frame 1: initial render with styled text and wide characters.
	back := r.Back()
	back.SetString(2, 1, "GoatUI Title", cell.Cyan, cell.DefaultColor(), cell.AttrBold)
	back.SetString(2, 3, "Status: OK 日本語", cell.Green, cell.DefaultColor(), cell.AttrNone)

	if err := r.Render(drv.Writer()); err != nil {
		t.Fatalf("Frame 1 Render failed: %v", err)
	}
	harness.FeedFrom(drv)

	// FeedFrom should consume the MockDriver output buffer.
	if len(drv.OutBytes()) != 0 {
		t.Errorf("expected MockDriver output buffer to be cleared after FeedFrom, got %d bytes", len(drv.OutBytes()))
	}

	harness.AssertContains(t, "GoatUI Title")
	harness.AssertContains(t, "Status: OK 日本語")

	titleCell, ok := harness.Cell(2, 1)
	if !ok {
		t.Fatalf("Cell(2, 1) out of bounds")
	}
	if titleCell.Char != 'G' || titleCell.Fg.IsDefault() || titleCell.Fg.B() <= titleCell.Fg.R() || !titleCell.Attr.Has(cell.AttrBold) {
		t.Errorf("unexpected title cell style: %+v", titleCell)
	}

	// Frame 2: incremental diff update (only update row 3).
	back = r.Back()
	back.SetString(2, 1, "GoatUI Title", cell.Cyan, cell.DefaultColor(), cell.AttrBold)
	back.SetString(2, 3, "Status: UPDATED", cell.RGB(255, 165, 0), cell.DefaultColor(), cell.AttrItalic)

	if err := r.Render(drv.Writer()); err != nil {
		t.Fatalf("Frame 2 Render failed: %v", err)
	}
	harness.FeedFrom(drv)

	harness.AssertContains(t, "GoatUI Title")
	harness.AssertContains(t, "Status: UPDATED")
	if harness.Contains("OK 日本語") {
		t.Errorf("expected old status to be overwritten on incremental render, screen:\n%s", harness.String())
	}

	updatedCell, _ := harness.Cell(10, 3)
	if updatedCell.Char != 'U' || updatedCell.Fg != cell.RGB(255, 165, 0) || !updatedCell.Attr.Has(cell.AttrItalic) {
		t.Errorf("unexpected updated cell style: %+v", updatedCell)
	}
}
