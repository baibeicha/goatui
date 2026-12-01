# GoatUI 🐐

A high-performance, modern, Elm-inspired Terminal User Interface (TUI) framework for Go.

[![Go Report Card](https://goreportcard.com/badge/github.com/baibeicha/goatui)](https://goreportcard.com/report/github.com/baibeicha/goatui)
[![Go Reference](https://pkg.go.dev/badge/github.com/baibeicha/goatui.svg)](https://pkg.go.dev/github.com/baibeicha/goatui)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

GoatUI is built from scratch to provide a desktop-grade application experience inside standard and modern terminal emulators. It features a reactive unidirectional data flow (TEA), double-buffered diff rendering, TrueColor RGB support, multi-rune Unicode grapheme cluster handling, physical animation controllers, high-fidelity terminal graphics (Kitty, iTerm2, Sixel, Half-Block TrueColor, Braille), an fzf-style Omnibar, an embeddable PTY terminal widget, and built-in service screens.

---

## ✨ Features

- **⚡ Reactive TEA Architecture**:
  - Unidirectional architecture (`Init`, `Update`, `View`) inspired by Elm and Bubbletea.
  - Concurrency-safe non-blocking command batching (`tea.Batch`, `tea.Sequence`).
  - Automated terminal resize detection via signals and polling, plus optional frame-rate capping (`WithFPS`).
  - `FocusManager` (`pkg/tea`) for coordinated keyboard focus traversal across `Focusable` components.
- **🖥️ Dual-Buffer Diff Renderer & Grapheme Clusters**:
  - Radix diffing between front and back buffers with Mode 2026 synchronized output to minimize ANSI escape sequences.
  - Full TrueColor (24-bit RGB), 256-color, and 16-color palette support.
  - Multi-rune Unicode grapheme cluster width and rendering (`StringWidth`, `RuneWidth`), supporting ZWJ sequences, combining marks, variation selectors, skin-tone modifiers, and regional indicator flags, with strict rectangular clipping (`Buffer.SetClip`).
- **📐 Layout & Declarative UI System**:
  - Flexbox-like layout engine (`Fixed`, `Percent`, `Flex`, `FlexMin`, `FlexBounded`, `Min`, `Max`, `Ratio`).
  - Declarative `ui` primitives (`VBox`, `HBox`, `Card`, `StatCard`, `Badge`, `KeyHints`, `FormField`, `ScrollView`, `ToastManager`).
  - CSS-like box model with padding, borders, and embedded border titles (`Style.Title(...)`).
- **🎨 YAML Theme Engine**:
  - Live runtime theme switching with file watcher hot-reloading (`pkg/theme/watcher.go`).
  - Ships with built-in presets (`GoatDarkTheme`, `SynodicDarkTheme`, `DraculaTheme`, `CatppuccinTheme`, `NordTheme`, `MonokaiTheme`, `CyberpunkTheme`, `MatrixTheme`, `ForestTheme`).
- **🧭 Trie URL Router & Window Manager**:
  - Screen stack navigation with URL routing (`goat://...`, `file://...`, `http://...`), route parameters, and query parameters.
  - Multi-tier modal dialog overlay system (`AlertModal`, `ConfirmModal`, `InputModal`, `PasswordModal`).
  - Integrated **Omnibar** command palette (`Ctrl+K`) with fzf-like fuzzy matching, score sorting, title highlighting, command history, and `Tab` autocompletion.
- **🛡️ Role-Based Access Control (RBAC)**:
  - Route guards and role checks (`RequireAuth`, `RequireRole`, `RequirePermission`).
  - Component-level security visibility and authorization checks.
- **🧩 Rich Widget Library**:
  - **VirtualTable & VirtualList**: Virtualized scrolling for 100k+ rows / 1M+ items, mouse wheel support, and dynamic column sizing.
  - **TextInput & TextArea**: Single-line input (password masking, readline shortcuts, validation) and multi-line `TextArea` editor (vertical/horizontal scrolling, optional line numbers, read-only mode, mouse support).
  - **TerminalWidget & VTerm**: Embeddable virtual terminal emulator with ANSI/VT escape decoding, 16/256/TrueColor SGR, alternate screen buffer, scrollback history, and cross-platform PTY sessions (`StartShell` via ConPTY on Windows, PTY on Linux, piped shell fallback on BSD/macOS).
  - **DataGridWidget & MarkdownRenderer**: Paginated filterable tabular grid with CSV export, and structured markdown preview renderer.
  - **Interactive Controls**: `Tabs`, `TreeView`, `Checkbox`/`CheckboxGroup`, `RadioButton`/`RadioGroup`, `Button`, `Select`, `Slider`, `Divider`, `Spinner`, `ColorPickerModal`, `Gauge`, `Sparkline`, `Histogram`, and `BrailleCanvas`.
  - **ScrollView**: Viewport-clipped vertical scrolling container with optional scrollbar for wrapping any `ui.View`.
- **🎬 Physics & Animation Engine**:
  - Spring dynamics with configurable stiffness, damping, and mass.
  - Easing curves (`Linear`, `EaseInQuad`..`EaseInOutBounce`, etc.), `SequenceController`, `ParallelController`, and `SmoothFloat`.
  - 2D `ParticleSystem` for confetti and spark effects.
- **🖼️ Terminal Graphics & Media**:
  - Capability auto-detection (`DetectProtocol`) evaluating in order: **Kitty Graphics** (`KittyEncoder`), **iTerm2 Inline Images** (`ITerm2Encoder`), **DEC Sixel** (`SixelEncoder`), **Half-Block TrueColor** (`HalfBlockRenderer` with area-averaged/bilinear resampling and aspect ratio correction), and **Braille** (`BrailleRenderer` 2×4 dot matrix).
  - `ImageWidget` and `VideoPlayerWidget` supporting animated GIF playback and scaling modes (`ScaleFit`, `ScaleFill`, `ScaleStretch`).
- **📁 Built-in Services**:
  - **Interactive File Explorer** (`explorer.FileExplorerScreen`): Directory navigation, breadcrumb location bar, multi-file selection, cut/copy/paste, deletion, file preview, and configurable icon modes (`ASCII`, `Unicode`, `NerdFont`, `Emoji`).
  - **HTTP/HTTPS Viewer** (`network.HTTPViewerScreen`): Asynchronous HTTP GET inspector (`FetchURLCmd`) displaying status codes, latency, toggleable headers, and prettified JSON/scrollable body payloads.

---

## 🚀 Quick Start

### Installation

```bash
go get -u github.com/baibeicha/goatui
```

### Minimal TEA Application

```go
package main

import (
	"fmt"
	"os"

	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
)

type model struct {
	counter int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Key.HasCtrl() && msg.Key.Rune == 'c' {
			return m, tea.Quit
		}
		switch msg.Key.Type {
		case input.KeyEsc:
			return m, tea.Quit
		case input.KeyUp:
			m.counter++
		case input.KeyDown:
			m.counter--
		case input.KeyRune:
			switch msg.Key.Rune {
			case 'q', 'Q':
				return m, tea.Quit
			case '+', '=':
				m.counter++
			case '-':
				m.counter--
			}
		}
	}
	return m, nil
}

func (m model) View(frame *tea.Frame) {
	area := frame.Area()
	if area.IsEmpty() {
		return
	}

	box := style.NewStyle().
		Border(style.BorderRounded).
		BorderForeground(cell.ColorHex("#00D2FF")).
		Title(" GoatUI Counter ").
		AlignCenter().
		AlignMiddle()

	text := fmt.Sprintf("Counter: %d\n\n[Up/+] Increment  [Down/-] Decrement  [Q/Esc] Quit", m.counter)
	box.Draw(frame.Buffer, area, text)
}

func main() {
	if _, err := tea.NewProgram(model{}).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

---

## 🕹️ Running Examples

### 1. Full Desktop Application
Experience a multi-screen desktop application with `WindowManager`, `Router`, RBAC route guards, `FileExplorerScreen`, `HTTPViewerScreen` (via `http://...` in Omnibar), `ImageWidget`, `VideoPlayerWidget`, and `ParticleSystem`:

```bash
go run ./examples/desktop_app
```

**Key Controls in Desktop App:**
- `1` .. `6`: Switch tabs (`Dashboard`, `Processes`, `Admin`, `Settings`, `Files`, `Media`)
- `Ctrl+K`: Open Omnibar command palette and URL/file navigator (`http://...`, `https://...`, `file://...`, `/files/...`, `/processes/...`)
- `Tab`: Auto-complete Omnibar paths/commands
- `T`: Toggle Admin/Guest role (live RBAC route guard demo)
- `I` (in Settings / Explorer): Cycle file explorer icon modes (`ASCII` -> `Unicode` -> `NerdFont` -> `Emoji`)
- `C` (in Media tab): Launch confetti & spark particle effects (`M`: toggle Braille/Half-block, `P`: play/pause video, `N`: next frame, `F`: cycle scale mode, `B`: trigger bouncy spring)
- `Esc`: Pop screen / go back or close modal; `Q`: Exit

### 2. Quick Dashboard (`goatui.NewApp`)
Batteries-included rapid dashboard built with the `goatui.NewApp` scaffold, KPI `StatCard`s, `Histogram`, `Spinner`, `CheckboxGroup`, `RadioGroup`, `Slider`, `Select`, `Button`, toasts, and modal dialogs:

```bash
go run ./examples/quick_dashboard
```

### 3. Widget Showcase
Inspect individual low-level layouts, `BrailleCanvas`, `Sparkline`, `Gauge`, `VirtualTable`, and hit-tested mouse regions:

```bash
go run ./examples/showcase
```

---

## 🧪 Testing

Run all unit and integration tests with Go race detector:

```bash
go test -race -count=1 ./...
```

Headless UI verification is powered by `testkit.MockDriver` and `testkit.ScreenHarness`:
- `testkit.NewMockDriver(width, height)` injects key, mouse, and resize events without a physical TTY.
- `testkit.NewScreenHarness(width, height)` decodes rendered ANSI output from `MockDriver.OutBytes()` through `VTerm` so tests can assert against `Lines()`, `Line(y)`, `Contains(substr)`, `AssertContains(t, substr)`, and `Cell(x, y)`.

---

## 📁 Repository Structure

```text
goatui/
├── examples/
│   ├── desktop_app/     # Full-featured multi-screen desktop application
│   ├── quick_dashboard/ # High-level goatui.NewApp dashboard & controls demo
│   └── showcase/        # Interactive widget & layout showcase
├── pkg/
│   ├── animation/       # Physics springs, easings, particles, and sequences
│   ├── core/
│   │   ├── buffer/      # Memory cell buffer, clipping, rune/grapheme width
│   │   ├── cell/        # 24-bit TrueColor cells and text styling attributes
│   │   └── renderer/    # Double-buffered terminal diff engine (Mode 2026)
│   ├── driver/          # Cross-platform raw terminal driver & Kitty/VT input parser
│   ├── layout/          # Flexbox constraints and box positioning
│   ├── media/           # Kitty, iTerm2, Sixel, Half-block, and Braille graphics
│   ├── router/          # Trie URL router and route context
│   ├── security/        # RBAC role management and permissions
│   ├── services/
│   │   ├── explorer/    # File explorer with multi-select and icon sets
│   │   └── network/     # Asynchronous HTTP/HTTPS response viewer
│   ├── spatial/         # Rectangles, 2D coordinates, and hit-test spatial map
│   ├── style/           # CSS-like styling, borders, and box decoration
│   ├── tea/             # Elm-inspired reactive runtime, FrameArena, FocusManager
│   ├── terminal/        # VTerm ANSI emulator, PTYSession, TerminalWidget
│   ├── testkit/         # MockDriver and ScreenHarness for headless testing
│   ├── theme/           # YAML theme definitions and live file watcher
│   ├── ui/              # Declarative VBox/HBox, Cards, ScrollView, Toasts
│   ├── validation/      # Declarative field and form validation rules
│   ├── widgets/         # VirtualTable, TextInput, TextArea, DataGrid, Markdown, etc.
│   └── window/          # WindowManager, Screen life-cycle, Modals, Omnibar
├── themes/              # Built-in YAML color schemes
├── app.go               # Batteries-included App scaffold
├── goatui.go            # High-level framework facade
└── README.md
```

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
