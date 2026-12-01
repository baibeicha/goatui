---
name: goatui-app-creator
description: >-
  Build high-performance, modern, Elm-inspired Terminal User Interface (TUI)
  applications in Go using the GoatUI framework. Use when the user asks to
  create, scaffold, design, or implement TUI apps, dashboards, monitoring
  tools, file explorers, or terminal widgets using goatui.
---

# GoatUI TUI Application Creator

## Overview

GoatUI (`github.com/baibeicha/goatui`) is a high-performance, modern, Elm-inspired Terminal User Interface framework for Go. It features:
- **The Elm Architecture (TEA)**: Unidirectional `Init -> Update -> View` data flow, `WithFPS` frame-rate capping, `FrameArena`, and `FocusManager` for keyboard focus traversal across `Focusable` components.
- **Dual-Buffer Radix Diff Renderer**: Flat contiguous memory layout (zero pointer chasing), Mode 2026 synchronized output, ANSI escape minimization, TrueColor RGB / 256-color / 16-color support, and multi-rune Unicode grapheme cluster handling (`StringWidth`, `RuneWidth`).
- **Flexbox & Declarative UI Engine**: Proportional division with `Fixed`, `Percent`, `Flex`, `FlexMin`, `FlexBounded`, `Min`, `Max`, `Ratio` constraints, plus `VBox`/`HBox` (`Container`), `Card`, `StatCard`, `Badge`, `KeyHints`, `FormField`, `ScrollView`, and `ToastManager`.
- **Batteries-Included `App` Scaffold**: `goatui.NewApp(title)` for rapid multi-tab dashboards (`examples/quick_dashboard`).
- **Rich Interactive Widget Suite**: `VirtualTable` (100k+ virtual rows), `VirtualList` (1M+ items), `DataGridWidget`, `TextInput`, `TextArea` (multi-line editor), `TerminalWidget` / `VTerm` (embedded PTY/ConPTY terminal emulator), `MarkdownRenderer`, `ColorPickerModal`, `Tabs`, `TreeView`, `Checkbox`, `RadioGroup`, `Button`, `Select`, `Slider`, `Divider`, `Spinner`, `Gauge`, `Sparkline`, `Histogram`, `BrailleCanvas`, `ImageWidget`, `VideoPlayerWidget`.
- **Terminal Graphics**: Auto-negotiated protocol priority (`DetectProtocol`): `ProtoKitty` (`KittyEncoder`), `ProtoITerm2` (`ITerm2Encoder`), `ProtoSixel` (`SixelEncoder`), `ProtoHalfBlock` (`HalfBlockRenderer`), and `ProtoBraille` (`BrailleRenderer`).
- **Full Window & Route Management**: Stack navigation, URL routing (`goat://...`, `file://...`, `http://...`), modals (`AlertModal`, `ConfirmModal`, `InputModal`, `PasswordModal`), and `Omnibar` command palette (`Ctrl+K`) with fzf fuzzy matching.
- **Theme Engine**: Runtime hot-reloading with built-in presets (`GoatDarkTheme`, `SynodicDarkTheme`, `DraculaTheme`, `CatppuccinTheme`, `NordTheme`, `MonokaiTheme`, `CyberpunkTheme`, `MatrixTheme`, `ForestTheme`).
- **Role-Based Access Control (RBAC)**: Route guards (`RequireAuth`, `RequireRole`, `RequirePermission`).
- **Physics & Animations**: Spring dynamics, easing curves, `SequenceController`, `ParallelController`, `SmoothFloat`, and 2D particle effects.

---

## Dependencies

In your application's `go.mod`:
```go
module myapp

go 1.26.0

require github.com/baibeicha/goatui v0.0.0
```

---

## Quick Start: Minimal TEA Application

Every GoatUI application implements `tea.Model` (aliased as `goatui.Model`):

```go
package main

import (
	"fmt"
	"os"

	"github.com/baibeicha/goatui"
)

type model struct {
	counter int
}

func (m model) Init() goatui.Cmd {
	return nil
}

func (m model) Update(msg goatui.Msg) (goatui.Model, goatui.Cmd) {
	switch msg := msg.(type) {
	case goatui.KeyMsg:
		switch msg.Key.Type {
		case goatui.KeyEsc:
			return m, goatui.Quit
		case goatui.KeyUp:
			m.counter++
		case goatui.KeyDown:
			m.counter--
		case goatui.KeyRune:
			switch msg.Key.Rune {
			case 'q', 'Q':
				return m, goatui.Quit
			case '+', '=':
				m.counter++
			case '-':
				m.counter--
			}
		}
	}
	return m, nil
}

func (m model) View(f *goatui.Frame) {
	area := f.Area()
	if area.IsEmpty() {
		return
	}

	curTheme := goatui.DefaultTheme().Current()
	p := curTheme.Colors

	// Background fill
	f.Buffer.Fill(area, goatui.Cell{
		Rune:   ' ',
		Width:  1,
		FgType: goatui.DefaultColor().Type,
		BgType: p.Background.Type,
		Bg:     p.Background.Value,
	})

	// Centered card container
	cardW := min(46, area.Width-4)
	cardH := min(12, area.Height-2)
	cardArea := goatui.NewRect(
		area.X+max(0, (area.Width-cardW)/2),
		area.Y+max(0, (area.Height-cardH)/2),
		cardW,
		cardH,
	)

	cardStyle := goatui.NewStyle().
		Border(curTheme.Borders.Border).
		BorderForeground(p.Primary).
		Background(p.Background).
		Title(" Counter ").
		AlignHorizontal(goatui.AlignCenter).
		AlignVertical(goatui.AlignMiddle)

	content := fmt.Sprintf(
		"🐐 Counter Value: %d\n\n[↑ / +] Increment\n[↓ / -] Decrement\n[Q / Esc] Quit",
		m.counter,
	)
	cardStyle.Draw(f.Buffer, cardArea, content)
}

func main() {
	p := goatui.NewProgram(model{}, goatui.WithFPS(60))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
```

For rapid multi-tab dashboards without writing boilerplate `Update`/`View` loops, use `goatui.NewApp("My Dashboard")` (see `examples/quick_dashboard/main.go`).

---

## Layout System (Flexbox Engine & ScrollView)

Divide rectangular screens horizontally or vertically using constraints:

```go
// Split screen into Header (3 lines), Content (Flex), and Footer (1 line)
rows := goatui.SplitVertical(area,
    goatui.Fixed(3), // Exact cell count
    goatui.Flex(1),  // Proportional flex
    goatui.Fixed(1), // Exact cell count
)
headerArea  := rows[0]
contentArea := rows[1]
footerArea  := rows[2]

// Split Content horizontally into Sidebar (30%) and Main Panel (FlexMin)
cols := goatui.SplitHorizontal(contentArea,
    goatui.Percent(30), // 30% of available width
    goatui.FlexMin(20), // Flex weight 1, minimum 20 cells when space permits
)
sidebarArea := cols[0]
mainArea    := cols[1]
```

### Supported Constraints
- `goatui.Fixed(n)`: Exactly `n` terminal cells.
- `goatui.Percent(p)`: `p`% of available length.
- `goatui.Flex(factor)`: Proportional share of remaining space.
- `goatui.FlexMin(minSize)`: Flex weight 1 with minimum `minSize` cells.
- `goatui.FlexBounded(minSize, maxSize, flex)`: Flex distribution clamped to `[minSize, maxSize]`.
- `goatui.Min(n)`: At least `n` cells.
- `goatui.Max(n)`: At most `n` cells.
- `goatui.Ratio(num, den)`: Fractional length (`num / den`).

### Declarative `ScrollView`
Wrap any `goatui.View` in a viewport-clipped vertical scroll container with a scrollbar:
```go
sv := goatui.NewScrollView(contentView).
    SetContentHeight(100).
    SetShowScrollbar(true)
sv.ScrollDown(3)
sv.Draw(f.Buffer, panelArea)
```

---

## Core Widgets Guide

### 1. VirtualTable, VirtualList & DataGridWidget
`VirtualTable` handles 100,000+ rows with zero allocations on scrolling:

```go
cols := []goatui.TableColumn{
    {Title: "ID", Width: 8, Align: goatui.AlignRight},
    {Title: "Service", Flex: 1, MinWidth: 16, Align: goatui.AlignLeft},
    {Title: "Status", Width: 14, Align: goatui.AlignCenter},
}

table := goatui.NewTable(cols).
    SetTotalRows(50_000).
    SetBorder(goatui.TableBorderClean).
    SetZebra(true).
    SetSelectionPrefix("> ")

// On-demand row provider (called only for visible rows in viewport)
table.SetRowProvider(func(row int) []string {
    status := "RUNNING"
    if row%4 == 0 { status = "IDLE" }
    return []string{fmt.Sprintf("#%05d", row), fmt.Sprintf("worker-%d", row%10), status}
})

// Custom cell badge renderer
table.SetCellRenderer(func(buf *goatui.Buffer, col goatui.TableColumn, cellRect goatui.Rect, row, colIdx int, sel bool) bool {
    if colIdx == 2 { // Status
        status := "● ACTIVE"
        fg := goatui.ColorHex("#00FFAA")
        if row%4 == 0 {
            status = "○ IDLE"
            fg = goatui.ColorHex("#FFB86C")
        }
        goatui.RenderCellText(buf, cellRect, status, goatui.AlignCenter, 1, fg, goatui.DefaultColor(), goatui.AttrBold)
        return true
    }
    return false
})

// Handling table navigation and mouse events in Update:
table.HandleKey(keyMsg.Key, 10) // Supports Up/Down, PgUp/PgDn, Home/End, j/k/g/G
table.HandleMouse(mouseMsg, tableArea) // Mouse wheel scroll & row selection click

// VirtualList has identical navigation parity:
list := goatui.NewVirtualList(1_000_000, renderer)
list.HandleKey(keyMsg.Key, 10)
list.HandleMouse(mouseMsg, listArea)
```

For paginated, filterable datasets with CSV export, use `goatui.NewDataGridWidget(tableName, columns, rows)` with `goatui.DefaultDataGridTheme()`.

### 2. TextInput, TextArea & FocusManager
`TextInput` supports readline navigation shortcuts, password masking, placeholder ghost text, clipboard pasting, and click-to-position:

```go
input := goatui.NewTextInput()
input.SetPrompt("Password: ")
input.SetPlaceholder("Enter secret key...")
input.SetPasswordMode(true) // Mask characters as '•'
input.Focus()

// Multi-line TextArea editor (implements goatui.Focusable):
editor := goatui.NewTextArea().
    SetShowLineNumbers(true).
    SetPlaceholder("Write notes here...")

// Coordinate focus across Focusable components:
fm := goatui.NewFocusManager(editor)
// fm.Next(), fm.Prev(), fm.FocusIndex(i), fm.Focused()

// In Update:
switch msg := msg.(type) {
case goatui.KeyMsg:
    if input.HandleKey(msg.Key) {
        // Value changed or cursor moved
    }
    editor.HandleKey(msg.Key)
case goatui.PasteMsg:
    input.InsertString(msg.Text) // Paste text cleanly
case goatui.MouseMsg:
    input.HandleMouse(msg, inputArea)
    editor.HandleMouse(msg, editorArea)
}

// In View:
input.Draw(f.Buffer, inputArea)
editor.Draw(f.Buffer, editorArea)
```
**Built-in Keyboard Shortcuts (`TextInput`)**:
- Word left / right: `Ctrl+Left` / `Ctrl+Right` (or `Alt+Left` / `Alt+Right`) — supports full Unicode (Latin, Cyrillic, CJK)
- Word delete: `Ctrl+Backspace` / `Ctrl+W`
- Beginning / end of line: `Ctrl+A` / `Ctrl+E` (or `Home` / `End`)
- Clear before cursor: `Ctrl+U`
- Clear after cursor: `Ctrl+K`
- Paste: `tea.PasteMsg` via `input.InsertString(msg.Text)`
- Modifiers inspection: `key.HasCtrl()`, `key.HasAlt()`, `key.HasShift()`, `mouse.HasCtrl()`

### 3. TerminalWidget & VTerm (Embedded Shell / PTY)
Embed an interactive terminal emulator inside any GoatUI pane:

```go
term := goatui.NewTerminalWidget(80, 24).Focus()
term.SetOnDirty(func() { prog.Send(redrawMsg{}) })
if err := term.StartShell("", 80, 24); err != nil {
    // handle shell launch error
}
defer term.Close()

// In Update:
term.HandleKey(keyMsg.Key)         // Translates keys via KeyToVT and forwards to PTY
term.HandleMouse(mouseMsg, termArea) // Focus-on-click and scrollback wheel

// In View:
term.Draw(f.Buffer, termArea) // Auto-resizes VTerm and PTYSession to termArea
```

### 4. Tabs (Navigation Bar)
Tabs render horizontal tab items with hotkeys and badges:

```go
tabs := goatui.NewTabs(
    goatui.TabItem{ID: "/overview", Title: "Overview", Hotkey: '1'},
    goatui.TabItem{ID: "/metrics",  Title: "Metrics",  Hotkey: '2', Badge: "LIVE"},
    goatui.TabItem{ID: "/settings", Title: "Settings", Hotkey: '3'},
)

// In Update:
tabs.HandleKey(keyMsg.Key)
tabs.HandleMouse(mouseMsg)

// In View:
tabs.Draw(f.Buffer, navArea)
```

### 5. Gauge & Sparkline (Live Telemetry & Metrics)
```go
gauge := goatui.NewGauge().
    SetPercent(0.82).
    SetFg(goatui.ColorHex("#00FFAA")).
    SetBg(goatui.ColorHex("#222233")).
    SetAlign(goatui.AlignCenter)
gauge.Draw(f.Buffer, gaugeArea)

sparkline := goatui.NewSparkline([]float64{10, 24, 45, 80, 75, 90, 60, 40}).
    SetFg(goatui.ColorHex("#00D2FF"))
sparkline.Draw(f.Buffer, sparkArea)
```

### 6. BrailleCanvas & Terminal Graphics (Kitty / iTerm2 / Sixel / Half-Block)
`BrailleCanvas` provides 2x4 subpixels per terminal cell with Bresenham line drawing:

```go
canvas := goatui.NewBrailleCanvas(40, 10) // 80x40 virtual subpixels
canvas.DrawLine(0, 0, 79, 39)
canvas.SetPixel(40, 20)
canvas.Draw(f.Buffer, canvasArea)
```

For raster images and animated GIFs, `ImageWidget` and `VideoPlayerWidget` automatically negotiate protocols via `goatui.DetectProtocol()` (order: `ProtoKitty` -> `ProtoITerm2` -> `ProtoSixel` -> `ProtoHalfBlock` -> `ProtoBraille`), or you can encode directly with `NewKittyEncoder()`, `NewITerm2Encoder()`, `NewSixelEncoder()`, `NewHalfBlockRenderer()`, or `NewBrailleRenderer()`.

### 7. Select / Dropdown (Overlay Popups)
Select renders a single-choice dropdown that opens a floating popup menu using GoatUI's overlay rendering pass (`buf.AddOverlay`), ensuring dropdown items are never clipped by container boundaries and never overwritten by subsequent sibling widgets:

```go
selector := goatui.NewSelect("env", "Active Environment",
    goatui.SelectItem{ID: "prod", Label: "Production Cluster"},
    goatui.SelectItem{ID: "stage", Label: "Staging Sandbox"},
    goatui.SelectItem{ID: "local", Label: "Local Simulation"},
)

// In Update:
selector.HandleKey(keyMsg.Key)
selector.HandleMouse(mouseMsg)

// In View:
selector.Draw(f.Buffer, selectArea)
```

### 8. Declarative Input Validation & FormField (`pkg/validation` & `ui.FormField`)
GoatUI provides a declarative, reactive validation engine with built-in rules, automatic visual error feedback, and Form integration:

```go
// 1. Direct TextInput validation:
input := goatui.NewTextInput()
input.AddValidation(
    goatui.RuleRequired("Username is required"),
    goatui.RuleMinLength(3, "Must be at least 3 characters"),
    goatui.RuleAlphanumeric("Must contain only letters and digits"),
)
input.SetValidateOnChange(true) // Re-validate on every keystroke

// 2. Declarative FormField combining Label, Input, and Error:
field := goatui.NewFormField("Email Address", input).
    SetRequired(true).
    SetHelperText("We will never share your email.")
field.AddValidation(
    goatui.RuleRequired(),
    goatui.RuleEmail(),
)

// In Update:
field.HandleKey(keyMsg.Key)
field.HandleMouse(mouseMsg, fieldArea)

// In View:
field.Draw(f.Buffer, fieldArea)

// 3. Multi-field Form validation:
form := goatui.NewForm().
    Field("username", goatui.RuleRequired(), goatui.RuleMinLength(3)).
    Field("email", goatui.RuleRequired(), goatui.RuleEmail()).
    Field("age", goatui.RuleOptional(goatui.RuleIntRange(18, 120)))

res := form.Validate(map[string]string{
    "username": "alice",
    "email": "invalid-email",
})
if !res.IsValid() {
    fmt.Println("Error:", res.Error("email"))
}
```
**Built-in Validation Rules**:
- `goatui.RuleRequired(msg...)`
- `goatui.RuleMinLength(min, msg...)` / `goatui.RuleMaxLength(max, msg...)`
- `goatui.RuleLengthRange(min, max, msg...)`
- `goatui.RuleIntRange(min, max, msg...)` / `goatui.RuleFloatRange(min, max, msg...)`
- `goatui.RuleRegex(pattern, msg...)` / `goatui.TryRegex(pattern, msg)` (returns an error instead of panicking on invalid patterns)
- `goatui.RuleEmail(msg...)` / `goatui.RuleURL(msg...)`
- `goatui.RuleNumeric(msg...)` / `goatui.RuleAlpha(msg...)` / `goatui.RuleAlphanumeric(msg...)`
- `goatui.RuleCustom(fn)`
- `goatui.RuleOptional(rule)`

### 9. MarkdownRenderer & ColorPickerModal
- `mr := goatui.NewMarkdownRenderer(mdText)` parses headings, lists, task lists, code fences, blockquotes, and tables, and renders via `mr.Render(buf, x, y, w, h, scrollY, goatui.DefaultMarkdownStyle())`.
- `cp := goatui.NewColorPickerModal()` provides an interactive 2D HSV color wheel, brightness slider, and hex input (`cp.OpenForColor(...)`, `cp.HandleKey(...)`, `cp.Render(...)`).

---

## Desktop-Grade Architecture: WindowManager, Router & Omnibar

For complex multi-screen applications, use `WindowManager`:

```go
package main

import (
	"github.com/baibeicha/goatui"
)

func main() {
	r := goatui.NewRouter()

	// Register Routes
	r.Handle("/dashboard", func(ctx *goatui.RouteContext) any {
		return NewDashboardScreen()
	})
	r.Handle("/settings", func(ctx *goatui.RouteContext) any {
		return NewSettingsScreen()
	}, goatui.RequireAuth("/login")) // Protected route

	wm := goatui.NewWindowManager(r)
	wm.Push(NewDashboardScreen(), nil)

	// Ctrl+K automatically toggles the fzf Omnibar command palette!
	prog := goatui.NewProgram(wm)
	prog.Run()
}
```

### Modals & Dialogs
Built-in modals (`AlertModal`, `ConfirmModal`, `NewInputModal`, `NewPasswordModal`) automatically sequence `CloseModalMsg` when confirmed/cancelled/dismissed, so callbacks only need to return follow-up commands (or `nil`):
```go
// Show an input modal
wm.ShowModal(goatui.NewInputModal(
    "Rename File",
    "Enter new filename:",
    "current.txt",
    func(val string) goatui.Cmd {
        // Confirmed (modal closes automatically)
        return nil
    },
    nil, // Cancelled (modal closes automatically)
))

// Show password dialog
wm.ShowModal(goatui.NewPasswordModal(
    "Authentication",
    "Enter Root Password:",
    func(pass string) goatui.Cmd {
        // Authenticate
        return nil
    },
    nil,
))
```

---

## Theming & Live Hot-Reloading

GoatUI comes with rich TrueColor themes out of the box:
- `goatui.GoatDarkTheme`
- `goatui.SynodicDarkTheme`
- `goatui.DraculaTheme`
- `goatui.CatppuccinTheme`
- `goatui.NordTheme`
- `goatui.MonokaiTheme`
- `goatui.CyberpunkTheme`
- `goatui.MatrixTheme`
- `goatui.ForestTheme`

### Switching Themes at Runtime:
```go
goatui.SwitchTheme("Cyberpunk")
```

### Loading External YAML Themes:
```yaml
name: HackerNeon
borders: rounded
colors:
  primary: "#00FF66"
  secondary: "#008833"
  background: "#050A05"
  foreground: "#CCFFCC"
  success: "#00FF88"
  warning: "#FFCC00"
  danger: "#FF0033"
  info: "#00CCFF"
  muted: "#336633"
  accent: "#55FF99"
```

```go
goatui.DefaultTheme().LoadFile("themes/custom.yaml")
```

---

## Headless Testing with `testkit.MockDriver` & `ScreenHarness`

Write automated regression tests for your UI without opening a terminal:

```go
package main_test

import (
	"testing"
	"github.com/baibeicha/goatui"
	"github.com/baibeicha/goatui/pkg/testkit"
)

func TestAppNavigation(t *testing.T) {
	mockDrv := testkit.NewMockDriver(80, 24)
	app := initialModel()

	prog := goatui.NewProgram(app, goatui.WithDriver(mockDrv))

	// Send key events programmatically
	mockDrv.SendRune('+')
	mockDrv.SendKey(goatui.KeyEnter, 0, 0)

	// Send quit
	mockDrv.SendKey(goatui.KeyEsc, 0, 0)

	finalModel, err := prog.Run()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m := finalModel.(myModel)
	if m.counter != 1 {
		t.Errorf("expected counter 1, got %d", m.counter)
	}

	// Assert against rendered terminal output using ScreenHarness
	harness := goatui.NewScreenHarness(80, 24)
	harness.FeedFrom(mockDrv)
	harness.AssertContains(t, "Counter")
}
```

---

## Common Mistakes & Best Practices

1. **Border Titles vs Inner Text**: Use `style.NewStyle().Border(...).Title(" My Title ")` and `st.Draw(buf, area, "")` for bordered box titles. Passing the title as the 3rd argument to `st.Draw(buf, area, title)` renders it as the interior body text instead of the border title.
2. **Unclipped Strings**: Never call `buf.SetString(x, y, s, ...)` with long or untrusted strings without boundary checking. Use `buf.SetStringAligned(rect, s, align, ...)` or calculate visual width with `goatui.StringWidth(s)` (which supports full multi-rune grapheme clusters) to avoid overwriting borders.
3. **Byte Slicing vs Rune Slicing**: In Go, `s[:n]` slices BYTES, not characters! Truncating UTF-8 strings by byte count will slice in the middle of Cyrillic/CJK/emoji characters and corrupt display. Always slice by runes/graphemes or use `SetStringAligned` for truncation.
4. **Double Redraws**: GoatUI uses double-buffered radix diffing. Do NOT manually emit ANSI escape codes or cursor sequences inside `View()`; simply modify `f.Buffer` (or use `Buffer.AddGraphic` for inline Kitty/iTerm2/Sixel payloads).
5. **Blocking Commands in `Update`**: Never execute HTTP requests, file I/O, or sleeps directly in `Update()`. Wrap them in `tea.Cmd` (`func() tea.Msg`) so they run in background goroutines without freezing the UI.
6. **Mouse Click Handling**: Check `msg.IsLeftClick()` on `HitMsg` or `msg.Action == goatui.MousePress && msg.Button == goatui.MouseLeft` on `MouseMsg` to avoid handling both button press and release as duplicate clicks.
