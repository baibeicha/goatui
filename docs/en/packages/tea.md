# Package `tea`

Import path: `github.com/baibeicha/goatui/pkg/tea`

Package `tea` implements The Elm Architecture (TEA) runtime for terminal applications: `Model`, `Msg`, `Cmd`, `Program`, `Frame`, `FrameArena`, and `FocusManager`.

## Types

### Msg

`type Msg any` — represents any state update event in The Elm Architecture.

Helper function:
- `Quit() Msg`: Returns a `QuitMsg` to stop the program loop.

### Built-in Messages

- `QuitMsg struct{}`: Requests graceful termination of the program event loop.
- `WindowSizeMsg struct { Width int; Height int }`: Indicates that the terminal window was resized.
- `KeyMsg struct { input.Key }`: Wraps a keyboard event.
- `MouseMsg struct { input.Mouse }`: Wraps a mouse event with coordinates and action.
- `HitMsg struct { Target spatial.HitTarget; Mouse input.Mouse }`: Emitted when a mouse event intersects an interactive region in `SpatialMap`.
  - `(h HitMsg) ID() string`: Returns the registered hit target identifier.
  - `(h HitMsg) IsLeftClick() bool`: Returns `true` if triggered by a left button press.
- `PasteMsg struct { Text string }`: Contains text pasted from the OS clipboard.
- `FocusMsg struct{}`: Indicates the terminal window gained focus.
- `BlurMsg struct{}`: Indicates the terminal window lost focus.
- `KittyModeMsg struct { Flags int }`: Indicates that the terminal confirmed Kitty Keyboard Protocol support.

### Cmd

`type Cmd func() Msg` — represents an asynchronous command that yields a `Msg` upon completion.

Combinators:
- `Batch(cmds ...Cmd) Cmd`: Combines multiple commands to execute concurrently.
- `Sequence(cmds ...Cmd) Cmd`: Runs commands sequentially in a dedicated goroutine.
- `Tick(d time.Duration, fn func(t time.Time) Msg) Cmd`: Returns a `Cmd` that sends a message produced by `fn` after duration `d`.

### Model

`type Model interface` — implemented by applications running in The Elm Architecture.

Methods:
- `Init() Cmd`: Returns the initial command to run when the program begins.
- `Update(msg Msg) (Model, Cmd)`: Processes a message and returns the updated model along with an optional command.
- `View(frame *Frame)`: Renders the application state directly into the provided `Frame` buffer.

### Frame

Encapsulates the drawing canvas, scratch arena, and spatial interaction registry for a single frame.

Fields:
- `Buffer *buffer.Buffer`
- `Spatial *spatial.SpatialMap`
- `Arena *FrameArena`
- `CursorVisible bool`
- `CursorX int`
- `CursorY int`
- `CursorShape int`

Methods:
- `(f *Frame) Area() buffer.Rect`: Returns the full usable screen area of the current frame.
- `(f *Frame) HideCursor()`: Ensures the terminal hardware cursor is hidden for this frame.
- `(f *Frame) ShowCursor(x, y int, shape int)`: Registers the terminal hardware cursor position and DECSCUSR shape for this frame.
- `(f *Frame) RegisterHit(id string, area buffer.Rect, zIndex int, userData any)`: Registers an interactive region for automated mouse hit-testing.
- `(f *Frame) HitTest(x, y int) (spatial.HitTarget, bool)`: Checks if `(x, y)` intersects any registered component in this frame.

### FrameArena

Provides zero-allocation scratch storage for layout calculations, slices, and temporary buffers during frame rendering. Has unexported fields.

Constructor:
- `NewFrameArena(initialRects, initialBytes int) *FrameArena`: Allocates a scratch arena with initial capacities.

Methods:
- `(a *FrameArena) AllocBytes(n int) []byte`: Returns a slice of `n` bytes from the arena.
- `(a *FrameArena) AllocRects(n int) []buffer.Rect`: Returns a slice of `n` `Rect`s from the arena, growing only if capacity is exceeded.
- `(a *FrameArena) Reset()`: Resets the arena allocation offsets back to zero.

### Focusable

`type Focusable interface` — represents a UI component that can receive and lose keyboard focus.

Methods:
- `Focus()`
- `Blur()`
- `Focused() bool`

### FocusManager

Coordinates keyboard focus traversal across an ordered list of `Focusable` items. Has unexported fields.

Constructor:
- `NewFocusManager(items ...Focusable) *FocusManager`: Creates a `FocusManager` initialized with optional `Focusable` items (first non-nil item is focused by default).

Methods:
- `(fm *FocusManager) Register(items ...Focusable)`: Appends `Focusable` items (nil items are ignored; focuses first if none focused).
- `(fm *FocusManager) SetItems(items ...Focusable)`: Replaces the managed list while preserving focus on the currently focused item if it remains in the new list.
- `(fm *FocusManager) Next() Focusable`: Advances focus to the next item, wrapping around.
- `(fm *FocusManager) Prev() Focusable`: Moves focus to the previous item, wrapping around.
- `(fm *FocusManager) FocusIndex(index int) bool`: Moves focus directly to `index`; returns `false` if out of bounds.
- `(fm *FocusManager) Focused() Focusable`: Returns the currently focused item, or `nil`.
- `(fm *FocusManager) Index() int`: Returns the index of the currently focused item, or `-1` if none.
- `(fm *FocusManager) Len() int`: Returns the number of registered `Focusable` items.

### Program

Runs the main event loop for a `Model`. Has unexported fields.

Constructor:
- `NewProgram(initial Model, opts ...ProgramOption) *Program`: Initializes a new TEA program with options.

Methods:
- `(p *Program) Run(ctx ...context.Context) (Model, error)`: Executes the application event loop until termination. On unhandled panic, terminal restore hooks are executed before re-panicking.
- `(p *Program) Send(msg Msg)`: Injects a message into the program's event loop from any goroutine.
- `(p *Program) Quit()`: Terminates the program event loop.

### ProgramOption

`type ProgramOption func(*Program)` — configures the program runtime.

Options:
- `WithDriver(d driver.Driver) ProgramOption`: Specifies a custom terminal driver (e.g. `testkit.MockDriver`).
- `WithFPS(fps int) ProgramOption`: Caps the render frame rate when `fps > 0`; `<= 0` disables capping.
- `WithCatchCtrlC(catch bool) ProgramOption`: Configures whether `Ctrl+C` sends `KeyMsg` or halts the program immediately.
- `WithKittyKeyboard(flags ...int) ProgramOption`: Enables or configures Kitty Keyboard Protocol flags (defaults to `input.KittyModeDisambiguateEscapeCodes`).
- `WithoutKittyKeyboard() ProgramOption`: Disables Kitty Keyboard Protocol negotiation.
