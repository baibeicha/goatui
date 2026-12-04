# GoatUI Documentation

[Русская версия](README.ru.md)

Module: `github.com/baibeicha/goatui` (Go 1.26.0)

GoatUI is a terminal user interface (TUI) framework for Go built around The Elm Architecture (`tea`), a 16-byte cache-aligned cell grid (`core/cell`, `core/buffer`), double-buffered ANSI/SGR rendering (`core/renderer`), constraint-based layout (`layout`), and a rich widget and service ecosystem.

## Packages

### Core & Rendering
- [`core/cell`](en/packages/core-cell.md) — 16-byte terminal cell, color models (ANSI16, ANSI256, RGB), and style modifier bitflags.
- [`core/buffer`](en/packages/core-buffer.md) — 2D cell grid, `Rect` geometry, Unicode display width, text alignment, clipping, overlays, and grapheme clusters.
- [`core/renderer`](en/packages/core-renderer.md) — Double-buffered diffing renderer, minimal SGR sequences, cursor control, and Mode 2026 synchronized output.

### Terminal Driver & Input
- [`driver`](en/packages/driver.md) — OS terminal driver interface, configuration options, and emergency teardown hooks.
- [`driver/input`](en/packages/driver-input.md) — Unified keyboard, mouse, resize, paste, focus, and Kitty Keyboard Protocol events and parser.

### Runtime, Layout & Styling
- [`tea`](en/packages/tea.md) — The Elm Architecture runtime (`Model`, `Msg`, `Cmd`, `Program`, `Frame`, `FrameArena`, `FocusManager`).
- [`layout`](en/packages/layout.md) — Constraint-based horizontal and vertical rectangle splitting solver.
- [`style`](en/packages/style.md) — Immutable fluent `Style` builder, border presets, and box-drawing rune merging.
- [`theme`](en/packages/theme.md) — Semantic color palettes, built-in themes, YAML parsing, and hot-reload directory watcher.
- [`spatial`](en/packages/spatial.md) — Z-index-aware interactive hit-testing map for mouse events.

### UI, Widgets & Navigation
- [`ui`](en/packages/ui.md) — Declarative containers (`HBox`, `VBox`), rich text (`Span`, `Line`), `Card`, `FormField`, `ScrollView`, `ToastManager`, and `RenderStream`.
- [`widgets`](en/packages/widgets.md) — Interactive and data-visualization widgets (buttons, inputs, tables, grids, charts, markdown, color picker).
- [`window`](en/packages/window.md) — Screen stack navigation (`WindowManager`, `Screen`), modals, `Omnibar`, and `AccessDeniedScreen`.
- [`router`](en/packages/router.md) — Trie-based URL router with path parameters, query strings, middlewares, and `SessionStore`.
- [`security`](en/packages/security.md) — Authentication state (`SecurityManager`, `User`) and route guard middlewares.
- [`validation`](en/packages/validation.md) — Composable string validation rules, field `Validator`, and multi-field `Form` validator.

### Animation, Media & Embedded Terminal
- [`animation`](en/packages/animation.md) — Easing curves, interpolation, `AnimationController`, sequences, spring physics, and particle systems.
- [`media`](en/packages/media.md) — Terminal image and animated GIF rendering (Kitty, iTerm2, Sixel, Half-Block, Braille).
- [`terminal`](en/packages/terminal.md) — Virtual terminal emulator (`VTerm`), cross-platform PTY sessions, and `TerminalWidget`.

### Services & Testing
- [`services/explorer`](en/packages/services-explorer.md) — Dual-pane interactive file explorer screen with live preview.
- [`services/network`](en/packages/services-network.md) — Interactive HTTP/HTTPS inspector screen.
- [`testkit`](en/packages/testkit.md) — Headless `MockDriver` and `ScreenHarness` for automated testing.
