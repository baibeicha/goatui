package network

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/tea"
)

func TestHTTPViewerScreen(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Test-Header", "goatui-ok")
		_, _ = w.Write([]byte(`{"status":"ok","count":42}`))
	}))
	defer ts.Close()

	viewer := NewHTTPViewerScreen(ts.URL)
	cmd := viewer.Init()
	if cmd == nil {
		t.Fatalf("Expected non-nil cmd from Init()")
	}

	msg := cmd()
	respMsg, ok := msg.(HTTPResponseMsg)
	if !ok {
		t.Fatalf("Expected HTTPResponseMsg, got %T", msg)
	}
	if respMsg.StatusCode != 200 {
		t.Errorf("Expected 200 OK, got %d", respMsg.StatusCode)
	}

	// Update viewer with response
	viewer.Update(respMsg)
	if viewer.loading {
		t.Errorf("Viewer should no longer be loading")
	}
	if len(viewer.lines) == 0 {
		t.Errorf("Expected formatted lines in viewer")
	}

	// Test scroll Down
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})

	// Test View rendering
	buf := buffer.NewBuffer(80, 24)
	frame := &tea.Frame{Buffer: buf}
	viewer.View(frame)

	c := buf.Cell(2, 0)
	if c == nil || c.Rune == ' ' {
		t.Errorf("Expected rendered header in HTTPViewer")
	}

	// Verify saved headers are rendered in UI
	var rendered strings.Builder
	for y := 0; y < 24; y++ {
		for x := 0; x < 80; x++ {
			cell := buf.Cell(x, y)
			if cell != nil && cell.Rune != 0 {
				rendered.WriteRune(cell.Rune)
			}
		}
	}
	out := rendered.String()
	if !strings.Contains(out, "X-Test-Header") || !strings.Contains(out, "goatui-ok") {
		t.Errorf("Expected saved response headers to be rendered in UI, got:\n%s", out)
	}
}

func TestHTTPViewer_EmptyLinesPgDownNoPanic(t *testing.T) {
	viewer := NewHTTPViewerScreen("")
	// Must not panic when len(lines) == 0
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyPgDown}})
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})
	viewer.Update(tea.MouseMsg{Mouse: input.Mouse{Button: input.MouseWheelDown}})
	if viewer.scroll != 0 {
		t.Fatalf("expected scroll 0 on empty lines, got %d", viewer.scroll)
	}
	buf := buffer.NewBuffer(80, 20)
	viewer.View(&tea.Frame{Buffer: buf})
}

func TestHTTPViewer_CancelOnEscAndConsumesKey(t *testing.T) {
	started := make(chan struct{})
	canceled := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-time.After(3 * time.Second):
		}
	}))
	defer ts.Close()

	viewer := NewHTTPViewerScreen(ts.URL)
	cmd := viewer.Init()
	done := make(chan tea.Msg, 1)
	go func() {
		done <- cmd()
	}()

	<-started

	// Cancel via Esc while in-flight
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEsc}})
	if viewer.loading {
		t.Fatal("expected loading=false after Esc cancel")
	}

	msg := <-done
	resp, ok := msg.(HTTPResponseMsg)
	if !ok || resp.Err == nil {
		t.Fatalf("expected canceled HTTPResponseMsg error, got %+v", msg)
	}

	select {
	case <-canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("expected server request context to be canceled on Esc")
	}

	// Test URL input focus & ConsumesKey
	if viewer.ConsumesKey(input.Key{Type: input.KeyRune, Rune: 'a'}) {
		t.Fatal("expected ConsumesKey=false when URL input is not focused")
	}
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'e'}})
	if !viewer.ConsumesKey(input.Key{Type: input.KeyRune, Rune: 'a'}) {
		t.Fatal("expected ConsumesKey=true when URL input is focused")
	}
	viewer.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEsc}})
	if viewer.ConsumesKey(input.Key{Type: input.KeyRune, Rune: 'a'}) {
		t.Fatal("expected ConsumesKey=false after Esc cancels URL input")
	}
}
