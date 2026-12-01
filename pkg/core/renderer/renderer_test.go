package renderer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

func TestRendererInitialRender(t *testing.T) {
	r := NewRenderer(10, 2)
	r.SetSynchronized(true)

	// Draw text in back buffer
	r.Back().SetString(0, 0, "GoatUI", cell.ColorHex("#FF0000"), cell.DefaultColor(), cell.AttrBold)

	var buf bytes.Buffer
	if err := r.Render(&buf); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	out := buf.String()
	// Must contain Mode 2026 markers
	if !strings.Contains(out, "\x1b[?2026h") || !strings.Contains(out, "\x1b[?2026l") {
		t.Errorf("Expected Mode 2026 markers in output: %q", out)
	}
	// Must contain "GoatUI"
	if !strings.Contains(out, "GoatUI") {
		t.Errorf("Expected 'GoatUI' in output: %q", out)
	}
}

func TestRendererCleanFrameShortCircuit(t *testing.T) {
	r := NewRenderer(80, 24)
	r.Back().SetString(0, 0, "No change", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)

	var firstBuf bytes.Buffer
	_ = r.Render(&firstBuf)

	// Second render with no changes
	var secondBuf bytes.Buffer
	if err := r.Render(&secondBuf); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if secondBuf.Len() != 0 {
		t.Errorf("Expected 0 bytes emitted on clean frame, got %d bytes: %q", secondBuf.Len(), secondBuf.String())
	}
}

func TestRendererSparseUpdate(t *testing.T) {
	r := NewRenderer(80, 24)
	var discard bytes.Buffer
	_ = r.Render(&discard)

	// Update exactly one cell at (10, 5)
	r.Back().SetRune(10, 5, 'Z', cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)

	var updateBuf bytes.Buffer
	if err := r.Render(&updateBuf); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	out := updateBuf.String()
	if !strings.Contains(out, "Z") {
		t.Errorf("Expected 'Z' in output: %q", out)
	}
	// Cursor position for (10, 5) is 1-indexed (row 6, col 11) -> \x1b[6;11H
	if !strings.Contains(out, "\x1b[6;11H") {
		t.Errorf("Expected cursor move to \x1b[6;11H, got: %q", out)
	}
}

func TestAppendCursorMoveUnknownX(t *testing.T) {
	// When curX is -1 (unknown), appendCursorMove must emit absolute CUP (\x1b[1;2H)
	// and NEVER relative move (\x1b[2C)
	out := appendCursorMove(nil, -1, 0, 1, 0)
	expected := "\x1b[1;2H"
	if string(out) != expected {
		t.Errorf("Expected %q when curX=-1, got %q", expected, string(out))
	}
}

type noopWriter struct{}

func (noopWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func BenchmarkRendererCleanFrame(b *testing.B) {
	r := NewRenderer(120, 40)
	var nw noopWriter
	_ = r.Render(nw)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Render(nw)
	}
}

func BenchmarkRendererSparseFrame(b *testing.B) {
	r := NewRenderer(120, 40)
	var nw noopWriter
	_ = r.Render(nw)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Back().SetRune(10, 10, rune('A'+(i%26)), cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
		_ = r.Render(nw)
	}
}

func BenchmarkRendererFullFrame(b *testing.B) {
	r := NewRenderer(120, 40)
	var nw noopWriter

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Back().Fill(r.Back().Area(), cell.NewCell(rune('A'+(i%26)), 1))
		_ = r.Render(nw)
	}
}

func TestRendererCursorHideOnCleanFrame(t *testing.T) {
	r := NewRenderer(20, 5)
	r.SetSynchronized(true)

	// Frame 1: show cursor at (3, 2)
	r.ShowCursor(3, 2, CursorSteadyBar)
	var frame1 bytes.Buffer
	if err := r.Render(&frame1); err != nil {
		t.Fatalf("Frame 1 failed: %v", err)
	}
	if !strings.Contains(frame1.String(), "\x1b[?25h") {
		t.Fatalf("Expected show cursor in frame 1, got %q", frame1.String())
	}

	// Frame 2: clean frame, cursor unchanged -> 0 bytes emitted
	var frame2 bytes.Buffer
	if err := r.Render(&frame2); err != nil {
		t.Fatalf("Frame 2 failed: %v", err)
	}
	if frame2.Len() != 0 {
		t.Fatalf("Expected 0 redundant bytes on clean frame with unchanged cursor, got %d: %q", frame2.Len(), frame2.String())
	}

	// Frame 3: HideCursor with changesCount == 0 -> MUST emit \x1b[?25l
	r.HideCursor()
	var frame3 bytes.Buffer
	if err := r.Render(&frame3); err != nil {
		t.Fatalf("Frame 3 failed: %v", err)
	}
	if !strings.Contains(frame3.String(), "\x1b[?25l") {
		t.Fatalf("Expected hide cursor sequence on clean frame transition true->false, got %q", frame3.String())
	}

	// Frame 4: still hidden, clean frame -> 0 bytes emitted
	var frame4 bytes.Buffer
	if err := r.Render(&frame4); err != nil {
		t.Fatalf("Frame 4 failed: %v", err)
	}
	if frame4.Len() != 0 {
		t.Fatalf("Expected 0 bytes when cursor stays hidden, got %q", frame4.String())
	}
}

func TestRendererCursorShapeReset(t *testing.T) {
	r := NewRenderer(20, 5)
	r.SetSynchronized(false)

	// Frame 1: CursorSteadyBar (6)
	r.ShowCursor(2, 1, CursorSteadyBar)
	var frame1 bytes.Buffer
	if err := r.Render(&frame1); err != nil {
		t.Fatalf("Frame 1 failed: %v", err)
	}
	if !strings.Contains(frame1.String(), "\x1b[6 q") {
		t.Fatalf("Expected DECSCUSR 6 in frame 1, got %q", frame1.String())
	}

	// Frame 2: Reset shape back to CursorDefault (0) on clean frame -> must emit \x1b[0 q
	r.ShowCursor(2, 1, CursorDefault)
	var frame2 bytes.Buffer
	if err := r.Render(&frame2); err != nil {
		t.Fatalf("Frame 2 failed: %v", err)
	}
	if !strings.Contains(frame2.String(), "\x1b[0 q") {
		t.Fatalf("Expected DECSCUSR reset \\x1b[0 q, got %q", frame2.String())
	}
}

func TestRendererGraphemeClustersAndGraphics(t *testing.T) {
	r := NewRenderer(20, 5)
	r.SetSynchronized(true)

	r.Back().SetString(0, 0, "👨‍👩‍👧‍👦👋🏽e\u0301", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	payload := []byte("\x1b_Ga=T,f=24;AAAA\x1b\\")
	r.Back().AddGraphic(buffer.GraphicCommand{
		X:       1,
		Y:       2,
		Width:   4,
		Height:  2,
		Payload: payload,
	})

	var frame1 bytes.Buffer
	if err := r.Render(&frame1); err != nil {
		t.Fatalf("Frame 1 failed: %v", err)
	}
	out1 := frame1.String()
	for _, want := range []string{"👨‍👩‍👧‍👦", "👋🏽", "e\u0301"} {
		if !strings.Contains(out1, want) {
			t.Errorf("Expected grapheme cluster %q in output %q", want, out1)
		}
	}
	syncStart := strings.Index(out1, "\x1b[?2026h")
	gfxIdx := strings.Index(out1, string(payload))
	syncEnd := strings.Index(out1, "\x1b[?2026l")
	if syncStart < 0 || gfxIdx <= syncStart || syncEnd <= gfxIdx {
		t.Errorf("Expected graphic payload inside Mode 2026 sync frame, got %q", out1)
	}

	// Reset and replace cluster 0 with a different cluster at the same position: must re-render!
	r.Back().Reset()
	r.Back().SetString(0, 0, "👩‍💻", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	var frame2 bytes.Buffer
	if err := r.Render(&frame2); err != nil {
		t.Fatalf("Frame 2 failed: %v", err)
	}
	if !strings.Contains(frame2.String(), "👩‍💻") {
		t.Errorf("Expected updated cluster '👩‍💻' after Reset, got %q", frame2.String())
	}
}
