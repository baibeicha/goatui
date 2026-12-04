# Package `terminal`

Import path: `github.com/baibeicha/goatui/pkg/terminal`

Package `terminal` provides a virtual terminal emulator (`VTerm`), cross-platform PTY session management (`PTYSession`, `StartShell`), VT key translation (`KeyToVT`), and an embeddable `TerminalWidget`.

## Functions

- `KeyToVT(k input.Key) []byte`: Translates a GoatUI keyboard event into standard VT/xterm escape byte sequences.

## Types

### PTYSession

`type PTYSession interface` — represents an active interactive terminal pseudo-console session:
- `io.Reader`
- `io.Writer`
- `io.Closer`
- `Resize(cols, rows int) error`
- `Wait() (*os.ProcessState, error)`
- `Process() *os.Process`

Constructor:
- `StartShell(cwd string, cols, rows int) (PTYSession, error)`: Launches an interactive shell session using platform PTY (ConPTY on Windows with pipe fallback; POSIX PTY on Unix).

### VTCell

Represents a single styled character cell within the virtual terminal grid.

Fields:
- `Char rune`
- `Fg cell.Color`
- `Bg cell.Color`
- `Attr cell.Modifier`

### VTerm

Virtual terminal screen emulator with ANSI escape sequence decoding. Has unexported fields.

Fields:
- `Cols int`, `Rows int`
- `Screen [][]VTCell`, `Scrollback [][]VTCell`
- `MaxScrollback int`, `ScrollOffset int`
- `CursorX int`, `CursorY int`, `CursorVisible bool`
- `SavedX int`, `SavedY int`
- `TopMargin int`, `BottomMargin int`
- `CurFg cell.Color`, `CurBg cell.Color`, `CurAttr cell.Modifier`
- `DefFg cell.Color`, `DefBg cell.Color`

Constructor & methods:
- `NewVTerm(cols, rows int) *VTerm`
- `(v *VTerm) Write(p []byte) (int, error)`
- `(v *VTerm) Resize(cols, rows int)`
- `(v *VTerm) Clear()`
- `(v *VTerm) Scroll(delta int)`
- `(v *VTerm) GetScrollOffset() int`
- `(v *VTerm) Size() (int, int)`
- `(v *VTerm) Cursor() (int, int, bool)`
- `(v *VTerm) InAltScreen() bool`
- `(v *VTerm) ContentLines() []string`
- `(v *VTerm) Render(buf *buffer.Buffer, startX, startY, width, height int, defFg, defBg cell.Color, focused bool)`

### TerminalWidget

Wraps a `VTerm` and an optional `PTYSession` as a renderable, focusable UI widget. Has unexported fields.

- `NewTerminalWidget(cols, rows int) *TerminalWidget`
- `(w *TerminalWidget) StartShell(cwd string, cols, rows int) error`
- `(w *TerminalWidget) AttachPTY(session PTYSession)`
- `(w *TerminalWidget) SetPTY(session PTYSession)`
- `(w *TerminalWidget) PTY() PTYSession`
- `(w *TerminalWidget) VTerm() *VTerm`
- `(w *TerminalWidget) Close() error`
- `(w *TerminalWidget) Write(p []byte) (int, error)`
- `(w *TerminalWidget) Resize(cols, rows int) error`
- `(w *TerminalWidget) Focus() *TerminalWidget`
- `(w *TerminalWidget) Blur() *TerminalWidget`
- `(w *TerminalWidget) Focused() bool`
- `(w *TerminalWidget) HandleKey(k input.Key) bool`
- `(w *TerminalWidget) HandleMouse(m input.Mouse, area buffer.Rect) bool`
- `(w *TerminalWidget) Scroll(delta int)`
- `(w *TerminalWidget) ScrollOffset() int`
- `(w *TerminalWidget) ScrollToBottom()`
- `(w *TerminalWidget) SetScrollStep(lines int) *TerminalWidget`
- `(w *TerminalWidget) CursorPosition() (x, y int, visible bool)`
- `(w *TerminalWidget) ScreenCursorPosition(area buffer.Rect) (x, y int, visible bool)`
- `(w *TerminalWidget) SetDefaultColors(fg, bg cell.Color) *TerminalWidget`
- `(w *TerminalWidget) SetOnDirty(fn func()) *TerminalWidget`
- `(w *TerminalWidget) SetOnExit(fn func(error)) *TerminalWidget`
- `(w *TerminalWidget) Draw(buf *buffer.Buffer, area buffer.Rect)`
