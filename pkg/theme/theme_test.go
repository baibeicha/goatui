package theme

import (
	"sync"
	"testing"
	"time"

	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/style"
)

func TestParseThemeYAML(t *testing.T) {
	yamlData := `
name: "Cyberpunk"

colors:
  primary: "#FF007F"
  secondary: "#00F0FF"
  background: "#050505"
  foreground: "#EAEAEA"
  success: "#00FF66"
  danger: "#FF2A2A"

borders:
  style: "rounded"
`
	th, err := ParseThemeYAML(yamlData)
	if err != nil {
		t.Fatalf("Failed to parse YAML: %v", err)
	}

	if th.Name != "Cyberpunk" {
		t.Errorf("Expected name 'Cyberpunk', got %q", th.Name)
	}

	if th.Colors.Primary != cell.ColorHex("#FF007F") {
		t.Errorf("Primary color mismatch")
	}

	if th.Colors.Secondary != cell.ColorHex("#00F0FF") {
		t.Errorf("Secondary color mismatch")
	}

	if th.Borders.Name != "rounded" {
		t.Errorf("Expected border style 'rounded', got %q", th.Borders.Name)
	}
}

func TestThemeManager(t *testing.T) {
	tm := NewThemeManager()

	// Switch to Nord
	th, ok := tm.SetTheme("nord")
	if !ok {
		t.Fatalf("Expected Nord theme to exist")
	}
	if th.Name != "Nord" {
		t.Errorf("Expected Nord theme name, got %q", th.Name)
	}
	if tm.Current().Name != "Nord" {
		t.Errorf("Expected Current() to be Nord")
	}

	// Switch to Dracula
	th, ok = tm.SetTheme("dracula")
	if !ok || th.Name != "Dracula" {
		t.Errorf("Failed to switch to Dracula")
	}

	// Test GoatDark both with and without space
	th, ok = tm.SetTheme("GoatDark")
	if !ok || th.Name != "Goat Dark" {
		t.Errorf("Failed to switch to GoatDark (normalized)")
	}

	th, ok = tm.SetTheme("Goat Dark")
	if !ok || th.Name != "Goat Dark" {
		t.Errorf("Failed to switch to Goat Dark (with space)")
	}

	th, ok = tm.SetTheme("catppuccinmocha")
	if !ok || th.Name != "Catppuccin Mocha" {
		t.Errorf("Failed to switch to Catppuccin Mocha (normalized)")
	}

	// Non-existent theme
	_, ok = tm.SetTheme("non-existent-theme-xyz")
	if ok {
		t.Errorf("Expected false for non-existent theme")
	}
}

func TestResolveBorderBlockAndASCII(t *testing.T) {
	block := resolveBorder("block")
	if block.Name != "block" || block.Border != style.BorderBlock {
		t.Errorf("expected block border, got %+v", block)
	}

	ascii := resolveBorder("ASCII")
	if ascii.Name != "ascii" || ascii.Border != style.BorderASCII {
		t.Errorf("expected ascii border, got %+v", ascii)
	}
}

func TestParseThemeYAMLInlineComments(t *testing.T) {
	yamlData := `
name: "Neon" # theme display name

colors: # color palette section
  primary: #ff00aa # unquoted hex with trailing comment
  secondary: "#00f0ff" # quoted hex with trailing comment
  background: #112233
  accent: '#abcdef' # single-quoted hex

borders: # border config
  style: ascii # ascii border
`
	th, err := ParseThemeYAML(yamlData)
	if err != nil {
		t.Fatalf("ParseThemeYAML failed: %v", err)
	}
	if th.Name != "Neon" {
		t.Errorf("Name = %q, want %q", th.Name, "Neon")
	}
	if th.Colors.Primary != cell.ColorHex("#ff00aa") {
		t.Errorf("Primary = %+v, want #ff00aa", th.Colors.Primary)
	}
	if th.Colors.Secondary != cell.ColorHex("#00f0ff") {
		t.Errorf("Secondary = %+v, want #00f0ff", th.Colors.Secondary)
	}
	if th.Colors.Background != cell.ColorHex("#112233") {
		t.Errorf("Background = %+v, want #112233", th.Colors.Background)
	}
	if th.Colors.Accent != cell.ColorHex("#abcdef") {
		t.Errorf("Accent = %+v, want #abcdef", th.Colors.Accent)
	}
	if th.Borders.Name != "ascii" {
		t.Errorf("Borders.Name = %q, want 'ascii'", th.Borders.Name)
	}
}

func TestWatchDirectoryCancelIdempotentAndCleanup(t *testing.T) {
	tm := NewThemeManager()
	dir := t.TempDir()

	cancel1 := tm.WatchDirectory(dir, 50*time.Millisecond, nil)
	cancel2 := tm.WatchDirectory(dir, 50*time.Millisecond, nil)

	tm.mu.RLock()
	count := len(tm.watchers)
	tm.mu.RUnlock()
	if count != 2 {
		t.Fatalf("expected 2 active watchers, got %d", count)
	}

	// Concurrent/repeated cancels must not panic
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cancel1()
		}()
	}
	wg.Wait()
	cancel1()

	tm.mu.RLock()
	count = len(tm.watchers)
	tm.mu.RUnlock()
	if count != 1 {
		t.Fatalf("expected 1 watcher remaining after cancel1, got %d", count)
	}

	cancel2()
	cancel2()

	tm.mu.RLock()
	count = len(tm.watchers)
	tm.mu.RUnlock()
	if count != 0 {
		t.Fatalf("expected 0 watchers remaining after cancel2, got %d", count)
	}
}
