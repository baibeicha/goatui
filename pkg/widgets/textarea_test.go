package widgets

import (
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/tea"
)

var _ tea.Focusable = (*TextArea)(nil)

func TestTextArea_EditingAndNavigation(t *testing.T) {
	var lastChanged string
	ta := NewTextArea().SetOnChange(func(v string) {
		lastChanged = v
	})

	if !ta.Focused() {
		t.Fatal("expected NewTextArea to start focused")
	}

	// Type "Hello" + Enter + "World"
	for _, r := range "Hello" {
		if !ta.HandleKey(input.Key{Type: input.KeyRune, Rune: r}) {
			t.Fatalf("expected rune %q to be handled", r)
		}
	}
	if !ta.HandleKey(input.Key{Type: input.KeyEnter}) {
		t.Fatal("expected Enter to be handled")
	}
	for _, r := range "World" {
		ta.HandleKey(input.Key{Type: input.KeyRune, Rune: r})
	}

	if ta.Value() != "Hello\nWorld" || lastChanged != "Hello\nWorld" {
		t.Fatalf("unexpected value %q (lastChanged=%q)", ta.Value(), lastChanged)
	}
	if ta.LineCount() != 2 {
		t.Fatalf("expected 2 lines, got %d", ta.LineCount())
	}
	row, col := ta.Cursor()
	if row != 1 || col != 5 {
		t.Fatalf("expected cursor (1, 5), got (%d, %d)", row, col)
	}

	// Home / End / Up / Down
	ta.HandleKey(input.Key{Type: input.KeyHome})
	row, col = ta.Cursor()
	if row != 1 || col != 0 {
		t.Fatalf("expected cursor (1, 0) after Home, got (%d, %d)", row, col)
	}

	// Backspace at start of line 1 merges lines
	ta.HandleKey(input.Key{Type: input.KeyBackspace})
	if ta.Value() != "HelloWorld" {
		t.Fatalf("expected merged line 'HelloWorld', got %q", ta.Value())
	}
	row, col = ta.Cursor()
	if row != 0 || col != 5 {
		t.Fatalf("expected cursor (0, 5) after merge, got (%d, %d)", row, col)
	}

	// Delete merges next line
	ta.SetValue("AB\nCD")
	ta.SetCursor(0, 2)
	ta.HandleKey(input.Key{Type: input.KeyDelete})
	if ta.Value() != "ABCD" {
		t.Fatalf("expected 'ABCD' after Delete across newline, got %q", ta.Value())
	}

	// Ignore KeyRelease and Super modifier
	ta.HandleKey(input.Key{Type: input.KeyRune, Rune: 'Z', Action: input.KeyRelease})
	ta.HandleKey(input.Key{Type: input.KeyRune, Rune: 'Z', Mod: input.ModSuper})
	if ta.Value() != "ABCD" {
		t.Fatalf("expected release/super keys ignored, got %q", ta.Value())
	}

	// Focus / Blur
	ta.Blur()
	if ta.Focused() {
		t.Fatal("expected blurred")
	}
	if ta.HandleKey(input.Key{Type: input.KeyRune, Rune: 'X'}) {
		t.Fatal("blurred TextArea should not handle keys")
	}
	ta.Focus()
	if !ta.Focused() {
		t.Fatal("expected focused")
	}
}

func TestTextArea_ScrollingAndDraw(t *testing.T) {
	var lines []string
	for i := 0; i < 15; i++ {
		lines = append(lines, "0123456789ABCDEFGHIJ")
	}
	ta := NewTextArea().
		SetShowLineNumbers(true).
		SetValue(strings.Join(lines, "\n"))

	buf := buffer.NewBuffer(15, 5)
	area := buffer.NewRect(0, 0, 15, 5)
	ta.Draw(buf, area)

	sy, sx := ta.ScrollOffset()
	if sy == 0 || sx == 0 {
		t.Fatalf("expected both vertical and horizontal scroll > 0 when cursor at bottom-right, got (%d, %d)", sy, sx)
	}

	// Ctrl+Home jumps to (0, 0) and resets scroll on Draw
	ta.HandleKey(input.Key{Type: input.KeyHome, Mod: input.ModCtrl})
	ta.Draw(buf, area)
	sy, sx = ta.ScrollOffset()
	if sy != 0 || sx != 0 {
		t.Fatalf("expected scroll (0, 0) after Ctrl+Home, got (%d, %d)", sy, sx)
	}

	// Verify cursor rendered with AttrReverse at text start (after line number gutter " 1 │ " -> width 5)
	c := buf.Cell(5, 0)
	if c == nil || !c.Modifier.Has(cell.AttrReverse) || c.Rune != '0' {
		t.Fatalf("expected reversed cursor cell '0' at (5,0), got %+v", c)
	}

	// Mouse wheel down scrolls
	ta.HandleMouse(tea.MouseMsg{Mouse: input.Mouse{Button: input.MouseWheelDown, X: 6, Y: 1}}, area)
	sy, _ = ta.ScrollOffset()
	if sy == 0 {
		t.Fatal("expected vertical scroll > 0 after mouse wheel down")
	}
}
