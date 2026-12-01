package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
	"github.com/baibeicha/goatui/pkg/validation"
	"github.com/baibeicha/goatui/pkg/widgets"
)

func TestSpansAndLine(t *testing.T) {
	line := NewLine(
		Bold("Title: "),
		Color("Value", cell.ColorHex("#00FFAA")),
		BadgeSpan("OK", cell.ColorHex("#000000"), cell.ColorHex("#00FFAA")),
	)

	if line.Width() <= 0 {
		t.Fatal("expected positive width for line")
	}

	// Render to buffer
	buf := buffer.NewBuffer(40, 2)
	line.Render(buf, 0, 0, 40)

	// Export to ANSI
	ansi := line.ANSI()
	if !strings.Contains(ansi, "Title:") || !strings.Contains(ansi, "Value") {
		t.Fatalf("expected ANSI string to contain line text, got: %s", ansi)
	}
}

func TestContainers(t *testing.T) {
	box := VBox(
		Fixed(1, Text("Header")),
		Flex(1, HBox(
			Percent(50, Text("Left")),
			Percent(50, Text("Right")),
		)),
		Fixed(1, Text("Footer")),
	)

	buf := buffer.NewBuffer(40, 10)
	box.Draw(buf, buffer.NewRect(0, 0, 40, 10))

	// Test Padding and Center
	padded := Pad(1, Text("Padded"))
	padded.Draw(buf, buffer.NewRect(0, 0, 10, 5))

	centered := Center(6, 1, Text("Center"))
	centered.Draw(buf, buffer.NewRect(0, 0, 20, 5))
}

func TestComponents(t *testing.T) {
	card := NewCard("System Status", Text("All services operational")).
		SetSubtitle("Production").
		SetFooter(Text("Last checked: Just now"))

	buf := buffer.NewBuffer(40, 8)
	card.Draw(buf, buffer.NewRect(0, 0, 40, 8))

	stat := NewStatCard("LATENCY", "14 ms", "2.1 ms faster").
		SetUp(true).
		SetAccent(cell.ColorHex("#00FFAA"))
	stat.Draw(buf, buffer.NewRect(0, 0, 20, 5))

	badge := NewBadge("ONLINE", cell.ColorHex("#000000"), cell.ColorHex("#00FFAA"))
	badge.Draw(buf, buffer.NewRect(0, 0, 10, 1))

	kh := NewKeyHints(
		KeyHint{Key: "Enter", Desc: "Select"},
		KeyHint{Key: "Esc", Desc: "Back"},
	)
	kh.Draw(buf, buffer.NewRect(0, 0, 40, 1))

	// Test Card header color
	headerFg := cell.ColorHex("#FF00FF")
	card2 := NewCard("Custom Header", Text("Content")).SetHeaderColor(headerFg)
	buf2 := buffer.NewBuffer(30, 5)
	card2.Draw(buf2, buffer.NewRect(0, 0, 30, 5))
	// Cell at (3, 0) should have the header foreground color
	c := buf2.Cell(3, 0)
	if c == nil || c.Fg != headerFg.Value {
		t.Fatalf("expected card title cell to have header color %v, got %v", headerFg.Value, c.Fg)
	}

	// Test ToastManager with zero maxShow and small screen
	tm := &ToastManager{}
	tm.Info("Title", "Message")
	if tm.Count() != 1 {
		t.Fatalf("expected 1 toast with zero maxShow, got %d", tm.Count())
	}
	smallBuf := buffer.NewBuffer(5, 3)
	tm.Draw(smallBuf, buffer.NewRect(0, 0, 5, 3)) // Should not panic
}

func TestRenderStream(t *testing.T) {
	var out bytes.Buffer
	rs := NewRenderStream(&out)

	rs.Println("Hello CLI")
	rs.Progress("Downloading", 0.5)
	rs.Progress("Over 100", 1.5)
	rs.Progress("Negative", -0.5)
	rs.Done("Completed")

	sp := widgets.NewSpinner(widgets.SpinnerDots, "Loading...")
	rs.Spinner("Work in progress", sp)
	rs.ClearLine()

	content := out.String()
	if !strings.Contains(content, "Hello CLI") || !strings.Contains(content, "Downloading") {
		t.Fatalf("expected stream output to contain keywords, got: %s", content)
	}
}

func TestFormField(t *testing.T) {
	field := NewFormField("Username", nil).
		SetRequired(true).
		SetHelperText("Choose a unique username")

	if field.Label() != "Username" {
		t.Fatalf("expected label Username, got %s", field.Label())
	}
	if !field.Required() {
		t.Fatal("expected field to be required")
	}
	if field.HelperText() != "Choose a unique username" {
		t.Fatalf("expected helper text, got %s", field.HelperText())
	}

	// Initially empty -> invalid because Required rule was added
	if field.IsValid() {
		t.Fatal("expected invalid when empty")
	}
	if field.ErrorMessage() != "This field is required" {
		t.Fatalf("expected required error message, got %s", field.ErrorMessage())
	}

	// Set value
	field.SetValue("alice")
	if !field.IsValid() {
		t.Fatalf("expected valid for alice, got %s", field.ErrorMessage())
	}
	if field.Value() != "alice" {
		t.Fatalf("expected alice, got %s", field.Value())
	}

	// Focus and Blur
	field.Focus()
	if !field.Focused() {
		t.Fatal("expected focused")
	}
	field.Blur()
	if field.Focused() {
		t.Fatal("expected blurred")
	}

	// Multiline draw (height 3)
	buf3 := buffer.NewBuffer(40, 3)
	field.Draw(buf3, buffer.NewRect(0, 0, 40, 3))

	// Multiline draw with error (height 3)
	field.SetValue("")
	field.Validate()
	buf3Err := buffer.NewBuffer(40, 3)
	field.Draw(buf3Err, buffer.NewRect(0, 0, 40, 3))

	// Line 2 should have the error icon
	hasErrRune := false
	for x := 0; x < 40; x++ {
		c := buf3Err.Cell(x, 2)
		if c != nil && c.Rune == '✖' {
			hasErrRune = true
			break
		}
	}
	if !hasErrRune {
		t.Fatal("expected error symbol on line 2 of multiline FormField")
	}

	// 2-line draw (height 2)
	buf2 := buffer.NewBuffer(40, 2)
	field.Draw(buf2, buffer.NewRect(0, 0, 40, 2))

	// 1-line draw (height 1)
	buf1 := buffer.NewBuffer(40, 1)
	field.Draw(buf1, buffer.NewRect(0, 0, 40, 1))

	// HandleKey and HandleMouse
	field.Focus()
	field.HandleKey(input.Key{Type: input.KeyRune, Rune: 'X'})
	if field.Value() != "X" {
		t.Fatalf("expected value 'X' after HandleKey, got '%s'", field.Value())
	}
	rect := buffer.NewRect(0, 0, 40, 3)
	handled := field.HandleMouse(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: 5, Y: 1}}, rect)
	if !handled {
		t.Fatal("expected HandleMouse to handle mouse press on input")
	}
}

func TestFormFieldSetRequiredIdempotent(t *testing.T) {
	field := NewFormField("Email", nil).
		AddValidation(validation.Optional(validation.Email()))

	field.SetRequired(true).SetRequired(true).SetRequired(true)
	res := field.Validate()
	if res.IsValid() {
		t.Fatal("expected empty required field to be invalid")
	}
	if len(res.AllErrors()) != 1 {
		t.Fatalf("expected exactly 1 validation error, got %d: %v", len(res.AllErrors()), res.AllErrors())
	}

	field.SetRequired(false)
	if field.Required() {
		t.Fatal("expected Required() to be false")
	}
	if !field.IsValid() {
		t.Fatalf("expected empty field to be valid after SetRequired(false), got %q", field.ErrorMessage())
	}
	if res := field.Validate(); !res.IsValid() {
		t.Fatalf("expected Validate() to pass after SetRequired(false), got %v", res.AllErrors())
	}

	// Non-required custom rule still runs
	field.SetValue("not-an-email")
	if res := field.Validate(); res.IsValid() {
		t.Fatal("expected Optional(Email) rule to fail for invalid email")
	}

	// Re-enabling required works cleanly
	field.SetValue("")
	field.SetRequired(true)
	if res := field.Validate(); res.IsValid() || len(res.AllErrors()) != 1 {
		t.Fatalf("expected 1 error after re-enabling required, got %v", res.AllErrors())
	}
}

func TestLineANSIHiddenAttr(t *testing.T) {
	line := NewLine(
		Styled("secret", style.NewStyle().Hidden(true)),
		Text(" visible"),
	)
	ansi := line.ANSI()
	if !strings.Contains(ansi, "\x1b[8m") {
		t.Fatalf("expected ANSI to contain \\x1b[8m, got %q", ansi)
	}
	if !strings.Contains(ansi, "\x1b[28m") {
		t.Fatalf("expected ANSI to contain \\x1b[28m, got %q", ansi)
	}
	if !strings.Contains(ansi, "secret") || !strings.Contains(ansi, "visible") {
		t.Fatalf("expected ANSI to contain text, got %q", ansi)
	}
}

func TestToastWrappingAndWideTitle(t *testing.T) {
	// Wide-rune wrapping must never exceed maxWidth display columns
	lines := wrapToastText("你好世界测试", 5, 2)
	if len(lines) != 2 {
		t.Fatalf("expected 2 wrapped lines, got %d: %v", len(lines), lines)
	}
	for i, l := range lines {
		if w := buffer.StringWidth(l); w > 5 {
			t.Fatalf("line %d %q has width %d > 5", i, l, w)
		}
	}
	if !strings.HasSuffix(lines[1], "…") {
		t.Fatalf("expected ellipsis on truncated wide-rune line, got %q", lines[1])
	}

	// Extra whitespace without truncation must NOT falsely append ellipsis
	noTrunc := wrapToastText("  hello   world\n\nfoo  ", 11, 2)
	if len(noTrunc) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(noTrunc), noTrunc)
	}
	if strings.Contains(noTrunc[1], "…") {
		t.Fatalf("unexpected ellipsis on non-truncated text: %v", noTrunc)
	}

	// Exact truncation of long single word across maxLines must append ellipsis
	truncWord := wrapToastText("aaaaaaaaa", 4, 2)
	if len(truncWord) != 2 || truncWord[0] != "aaaa" || truncWord[1] != "aaa…" {
		t.Fatalf("unexpected wrapped truncated word: %v", truncWord)
	}

	// Multi-byte UTF-8 title with short display width should still render close button [✕]
	tm := NewToastManager(4)
	tm.Info("✓✓✓✓", "ok") // each ✓ is 3 bytes (12 bytes) but 4 display columns
	buf := buffer.NewBuffer(40, 10)
	screen := buffer.NewRect(0, 0, 40, 10)
	tm.Draw(buf, screen)

	// cardRect: X = 40 - 30 - 1 = 9, Y = 1, Right = 39, closeBtnX = 36
	c := buf.Cell(36, 1)
	if c == nil || c.Rune != '✕' {
		t.Fatalf("expected close button '✕' at (36, 1), got %+v", c)
	}
}

func TestScrollView(t *testing.T) {
	content := ViewFunc(func(buf *buffer.Buffer, area buffer.Rect) {
		for y := 0; y < area.Height; y++ {
			rowText := string(rune('A' + y))
			buf.SetString(area.X, area.Y+y, rowText+"-row", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
		}
	})

	sv := NewScrollView(content).SetContentHeight(10)
	buf := buffer.NewBuffer(12, 6)
	area := buffer.NewRect(1, 1, 10, 4)

	// Top scroll (offset = 0) -> rows A, B, C, D
	sv.Draw(buf, area)
	if c := buf.Cell(1, 1); c == nil || c.Rune != 'A' {
		t.Fatalf("expected 'A' at top of viewport, got %+v", c)
	}
	if c := buf.Cell(1, 4); c == nil || c.Rune != 'D' {
		t.Fatalf("expected 'D' at bottom of viewport, got %+v", c)
	}
	// Clipping check: row outside area (y=5) should remain untouched
	if c := buf.Cell(1, 5); c != nil && c.Rune != ' ' && c.Rune != 0 {
		t.Fatalf("expected row below ScrollView area to be clipped, got %+v", c)
	}
	// Scrollbar thumb at top (x = area.Right()-1 = 10, y = 1)
	if sb := buf.Cell(10, 1); sb == nil || sb.Rune != '█' {
		t.Fatalf("expected scrollbar thumb '█' at (10, 1), got %+v", sb)
	}

	// Scroll down 3 rows -> offset = 3 -> rows D, E, F, G
	sv.ScrollDown(3)
	if sv.Offset() != 3 {
		t.Fatalf("expected offset 3, got %d", sv.Offset())
	}
	sv.Draw(buf, area)
	if c := buf.Cell(1, 1); c == nil || c.Rune != 'D' {
		t.Fatalf("expected 'D' at viewport top after ScrollDown(3), got %+v", c)
	}

	// ScrollToBottom -> maxOffset = 10 - 4 = 6 -> rows G, H, I, J
	sv.ScrollToBottom()
	sv.Draw(buf, area)
	if sv.Offset() != 6 {
		t.Fatalf("expected offset 6 at bottom, got %d", sv.Offset())
	}
	if c := buf.Cell(1, 4); c == nil || c.Rune != 'J' {
		t.Fatalf("expected 'J' at viewport bottom, got %+v", c)
	}
	// Scrollbar thumb should reach bottom row (x=10, y=4)
	if sb := buf.Cell(10, 4); sb == nil || sb.Rune != '█' {
		t.Fatalf("expected scrollbar thumb '█' at bottom (10, 4), got %+v", sb)
	}

	// PageUp / ScrollUp / ScrollToTop
	sv.PageUp()
	if sv.Offset() != 2 {
		t.Fatalf("expected offset 2 after PageUp, got %d", sv.Offset())
	}
	sv.ScrollUp(5)
	if sv.Offset() != 0 {
		t.Fatalf("expected offset clamped to 0, got %d", sv.Offset())
	}
	sv.ScrollToBottom().ScrollToTop()
	if sv.Offset() != 0 {
		t.Fatalf("expected offset 0 after ScrollToTop, got %d", sv.Offset())
	}
}

