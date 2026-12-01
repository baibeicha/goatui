package terminal

import (
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
)

func TestVTerm_ANSI_Decoding(t *testing.T) {
	vt := NewVTerm(80, 24)

	// Write simple text with CR LF
	_, _ = vt.Write([]byte("Hello, World!\r\nNext Line"))
	lines := vt.ContentLines()
	if !strings.HasPrefix(lines[0], "Hello, World!") {
		t.Fatalf("expected line 0 to start with 'Hello, World!', got %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "Next Line") {
		t.Fatalf("expected line 1 to start with 'Next Line', got %q", lines[1])
	}

	// Test Cursor Positioning: CUP \x1b[5;10H
	_, _ = vt.Write([]byte("\x1b[5;10HX"))
	if vt.CursorY != 4 || vt.CursorX != 10 {
		t.Fatalf("expected cursor at (10, 4), got (%d, %d)", vt.CursorX, vt.CursorY)
	}
	if vt.Screen[4][9].Char != 'X' {
		t.Fatalf("expected 'X' at (9, 4), got %c", vt.Screen[4][9].Char)
	}

	// Test SGR TrueColor RGB: \x1b[38;2;255;100;50m
	_, _ = vt.Write([]byte("\x1b[38;2;255;100;50mRGB\x1b[0m"))
	cellR := vt.Screen[4][10]
	if cellR.Char != 'R' {
		t.Fatalf("expected 'R', got %c", cellR.Char)
	}
	expectedFg := cell.RGB(255, 100, 50)
	if cellR.Fg != expectedFg {
		t.Fatalf("expected FG %v, got %v", expectedFg, cellR.Fg)
	}

	// Test SGR 256 colors: \x1b[38;5;208m
	_, _ = vt.Write([]byte("\x1b[38;5;208mC256\x1b[0m"))
	cell256 := vt.Screen[4][13]
	if cell256.Char != 'C' {
		t.Fatalf("expected 'C', got %c", cell256.Char)
	}
	if cell256.Fg.IsDefault() {
		t.Fatalf("expected non-default FG for 256 color")
	}

	// Test SGR Styles: Bold, Underline, Reverse
	_, _ = vt.Write([]byte("\x1b[1;4;7mStyled\x1b[0m"))
	cellStyle := vt.Screen[4][17]
	if cellStyle.Char != 'S' {
		t.Fatalf("expected 'S', got %c", cellStyle.Char)
	}
	if !cellStyle.Attr.Has(cell.AttrBold) || !cellStyle.Attr.Has(cell.AttrUnderline) || !cellStyle.Attr.Has(cell.AttrReverse) {
		t.Fatalf("expected bold+underline+reverse attributes, got %v", cellStyle.Attr)
	}

	// Test Clear Screen: \x1b[2J
	_, _ = vt.Write([]byte("\x1b[2J"))
	for y := 0; y < vt.Rows; y++ {
		for x := 0; x < vt.Cols; x++ {
			if vt.Screen[y][x].Char != ' ' {
				t.Fatalf("expected blank cell at (%d, %d), got %c", x, y, vt.Screen[y][x].Char)
			}
		}
	}
}

func TestVTerm_Scrollback_And_Wrapping(t *testing.T) {
	vt := NewVTerm(20, 5)

	for i := 0; i < 10; i++ {
		_, _ = vt.Write([]byte("Line\r\n"))
	}

	if len(vt.Scrollback) == 0 {
		t.Fatalf("expected scrollback to have saved lines, got %d", len(vt.Scrollback))
	}

	vt.Scroll(5)
	if vt.ScrollOffset != 5 {
		t.Fatalf("expected scroll offset 5, got %d", vt.ScrollOffset)
	}

	vt.Scroll(-10)
	if vt.ScrollOffset != 0 {
		t.Fatalf("expected scroll offset clamped to 0, got %d", vt.ScrollOffset)
	}
}

func TestVTerm_AlternateScreen(t *testing.T) {
	vt := NewVTerm(40, 10)
	_, _ = vt.Write([]byte("Main Screen Content"))

	// Enter Alternate Screen
	_, _ = vt.Write([]byte("\x1b[?1049h"))
	if !vt.inAltScreen {
		t.Fatal("expected to be in alternate screen buffer")
	}
	_, _ = vt.Write([]byte("Alt Screen Content"))
	linesAlt := vt.ContentLines()
	if !strings.HasPrefix(linesAlt[0], "Alt Screen Content") {
		t.Fatalf("expected alt screen content, got %q", linesAlt[0])
	}

	// Exit Alternate Screen
	_, _ = vt.Write([]byte("\x1b[?1049l"))
	if vt.inAltScreen {
		t.Fatal("expected to exit alternate screen buffer")
	}
	linesMain := vt.ContentLines()
	if !strings.HasPrefix(linesMain[0], "Main Screen Content") {
		t.Fatalf("expected main screen content restored, got %q", linesMain[0])
	}
}

func TestKeyToVT(t *testing.T) {
	// Simple Enter
	out := KeyToVT(input.Key{Type: input.KeyEnter})
	if len(out) != 1 || out[0] != '\r' {
		t.Fatalf("expected \\r for enter, got %v", out)
	}

	// Backspace
	out = KeyToVT(input.Key{Type: input.KeyBackspace})
	if len(out) != 1 || out[0] != 0x08 {
		t.Fatalf("expected 0x08 for backspace, got %v", out)
	}

	// Arrow Up
	out = KeyToVT(input.Key{Type: input.KeyUp})
	if string(out) != "\x1b[A" {
		t.Fatalf("expected \\x1b[A for up arrow, got %q", string(out))
	}
}

func TestVTerm_Render_WideChars(t *testing.T) {
	vt := NewVTerm(20, 4)
	_, _ = vt.Write([]byte("你好\r\n🚀A"))

	buf := buffer.NewBuffer(20, 4)
	vt.Render(buf, 0, 0, 20, 4, cell.DefaultColor(), cell.DefaultColor(), false)

	c0 := buf.Cell(0, 0)
	c1 := buf.Cell(1, 0)
	c2 := buf.Cell(2, 0)
	c3 := buf.Cell(3, 0)
	if c0.Rune != '你' || c0.Width != 2 {
		t.Fatalf("expected ('你', width 2) at (0,0), got (%q, width %d)", c0.Rune, c0.Width)
	}
	if c1.Width != 0 {
		t.Fatalf("expected continuation cell (width 0) at (1,0), got (rune %q, width %d)", c1.Rune, c1.Width)
	}
	if c2.Rune != '好' || c2.Width != 2 {
		t.Fatalf("expected ('好', width 2) at (2,0), got (%q, width %d)", c2.Rune, c2.Width)
	}
	if c3.Width != 0 {
		t.Fatalf("expected continuation cell (width 0) at (3,0), got (rune %q, width %d)", c3.Rune, c3.Width)
	}

	e0 := buf.Cell(0, 1)
	e1 := buf.Cell(1, 1)
	e2 := buf.Cell(2, 1)
	if e0.Rune != '🚀' || e0.Width != 2 {
		t.Fatalf("expected ('🚀', width 2) at (0,1), got (%q, width %d)", e0.Rune, e0.Width)
	}
	if e1.Width != 0 {
		t.Fatalf("expected continuation cell (width 0) at (1,1), got (rune %q, width %d)", e1.Rune, e1.Width)
	}
	if e2.Rune != 'A' || e2.Width != 1 {
		t.Fatalf("expected ('A', width 1) at (2,1), got (%q, width %d)", e2.Rune, e2.Width)
	}

	// Overwrite wide char with narrow char without resetting buf: trailing cell must clear to space.
	_, _ = vt.Write([]byte("\x1b[1;1HX "))
	vt.Render(buf, 0, 0, 20, 4, cell.DefaultColor(), cell.DefaultColor(), false)
	if got := buf.Cell(0, 0); got.Rune != 'X' || got.Width != 1 {
		t.Fatalf("expected ('X', width 1) at (0,0), got (%q, width %d)", got.Rune, got.Width)
	}
	if got := buf.Cell(1, 0); got.Rune != ' ' || got.Width != 1 {
		t.Fatalf("expected (' ', width 1) at (1,0), got (%q, width %d)", got.Rune, got.Width)
	}
}

func TestVTerm_Resize_InAltScreen(t *testing.T) {
	vt := NewVTerm(40, 10)
	_, _ = vt.Write([]byte("MainLine\x1b[9;36H"))

	// Enter alt screen, then resize
	_, _ = vt.Write([]byte("\x1b[?1049h"))
	_, _ = vt.Write([]byte("AltLine"))
	vt.Resize(20, 5)

	if vt.Cols != 20 || vt.Rows != 5 {
		t.Fatalf("expected 20x5, got %dx%d", vt.Cols, vt.Rows)
	}
	if len(vt.mainScreen) != 5 || len(vt.mainScreen[0]) != 20 {
		t.Fatalf("expected mainScreen resized to 20x5, got %dx%d", len(vt.mainScreen[0]), len(vt.mainScreen))
	}

	// Exit alt screen and verify dimensions & clamped cursor
	_, _ = vt.Write([]byte("\x1b[?1049l"))
	if len(vt.Screen) != 5 || len(vt.Screen[0]) != 20 {
		t.Fatalf("expected restored screen to be 20x5, got %dx%d", len(vt.Screen[0]), len(vt.Screen))
	}
	if vt.CursorX != 19 || vt.CursorY != 4 {
		t.Fatalf("expected restored cursor clamped to (19, 4), got (%d, %d)", vt.CursorX, vt.CursorY)
	}
	if !strings.HasPrefix(vt.ContentLines()[0], "MainLine") {
		t.Fatalf("expected MainLine preserved, got %q", vt.ContentLines()[0])
	}
}

func TestVTerm_SavedCursorClamp(t *testing.T) {
	vt := NewVTerm(40, 20)

	// CSI s / CSI u
	_, _ = vt.Write([]byte("\x1b[19;36H\x1b[s"))
	vt.Resize(10, 5)
	_, _ = vt.Write([]byte("\x1b[1;1H\x1b[u"))
	if vt.CursorX != 9 || vt.CursorY != 4 {
		t.Fatalf("expected CSI u cursor clamped to (9, 4), got (%d, %d)", vt.CursorX, vt.CursorY)
	}

	// DECSC (\x1b7) / DECRC (\x1b8)
	vt = NewVTerm(40, 20)
	_, _ = vt.Write([]byte("\x1b[19;36H\x1b7"))
	vt.Resize(12, 6)
	_, _ = vt.Write([]byte("\x1b[1;1H\x1b8"))
	if vt.CursorX != 11 || vt.CursorY != 5 {
		t.Fatalf("expected DECRC cursor clamped to (11, 5), got (%d, %d)", vt.CursorX, vt.CursorY)
	}
}
