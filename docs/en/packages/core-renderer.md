# Package `renderer`

Import path: `github.com/baibeicha/goatui/pkg/core/renderer`

Package `renderer` implements double-buffered terminal rendering with dirty-cell diffing, minimal ANSI/SGR escape sequence generation, hardware cursor control, and synchronized output (Mode 2026).

## Types

### CursorShape

`type CursorShape int` — defines hardware terminal cursor shapes via DECSCUSR escape sequences.

Constants:
- `CursorDefault CursorShape = 0`
- `CursorBlinkBlock CursorShape = 1`
- `CursorSteadyBlock CursorShape = 2`
- `CursorBlinkUnderline CursorShape = 3`
- `CursorSteadyUnderline CursorShape = 4`
- `CursorBlinkBar CursorShape = 5`
- `CursorSteadyBar CursorShape = 6`

### Renderer

Orchestrates double-buffered terminal rendering. Has unexported fields.

Constructor:
- `NewRenderer(width, height int) *Renderer`: Initializes a double-buffered renderer for the given dimensions.

Methods:
- `(r *Renderer) Back() *buffer.Buffer`: Returns the writable back buffer where models and widgets draw.
- `(r *Renderer) Front() *buffer.Buffer`: Returns the currently displayed front buffer.
- `(r *Renderer) HideCursor()`: Hides the terminal hardware cursor for the current frame.
- `(r *Renderer) ShowCursor(x, y int, shape CursorShape)`: Configures hardware cursor position and DECSCUSR shape for the current frame.
- `(r *Renderer) SetSynchronized(enabled bool)`: Enables or disables Mode 2026 synchronized output framing.
- `(r *Renderer) Resize(width, height int)`: Resizes both front and back buffers to new dimensions.
- `(r *Renderer) Render(out io.Writer) error`: Diffs the back buffer against the front buffer, writes optimized ANSI escape sequences into an internal reusable buffer, flushes them to `out`, and synchronizes the front buffer with the back buffer.
