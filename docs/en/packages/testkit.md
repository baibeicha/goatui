# Package `testkit`

Import path: `github.com/baibeicha/goatui/pkg/testkit`

Package `testkit` provides headless testing utilities: `MockDriver` for simulating terminal input/output in memory and `ScreenHarness` for decoding and asserting against rendered ANSI output.

## Types

### MockDriver

In-memory headless terminal driver implementing `driver.Driver`. Has unexported fields.

Constructor:
- `NewMockDriver(width, height int) *MockDriver`

`driver.Driver` methods:
- `(m *MockDriver) Init() error`
- `(m *MockDriver) Close() error`
- `(m *MockDriver) Size() (int, int, error)`
- `(m *MockDriver) Events() <-chan input.Event`
- `(m *MockDriver) Writer() io.Writer`
- `(m *MockDriver) Flush() error`

Test helpers:
- `(m *MockDriver) SendKey(kt input.KeyType, r rune, mod cell.Modifier)`
- `(m *MockDriver) SendRune(r rune)`
- `(m *MockDriver) SendText(s string)`
- `(m *MockDriver) SendMouse(x, y int, btn input.MouseButton, act input.MouseAction, mod cell.Modifier)`
- `(m *MockDriver) SendResize(width, height int)`
- `(m *MockDriver) OutBytes() []byte`
- `(m *MockDriver) OutString() string`
- `(m *MockDriver) ClearOut()`

### ScreenHarness

Wraps a `terminal.VTerm` to capture, decode, and assert against rendered ANSI output in headless tests. Has unexported fields.

Constructor:
- `NewScreenHarness(width, height int) *ScreenHarness`

Methods:
- `(h *ScreenHarness) Feed(data []byte)`
- `(h *ScreenHarness) FeedFrom(drv *MockDriver)`
- `(h *ScreenHarness) Reset()`
- `(h *ScreenHarness) VTerm() *terminal.VTerm`
- `(h *ScreenHarness) Cell(x, y int) (terminal.VTCell, bool)`
- `(h *ScreenHarness) Line(y int) string`
- `(h *ScreenHarness) Lines() []string`
- `(h *ScreenHarness) String() string`
- `(h *ScreenHarness) Contains(substr string) bool`
- `(h *ScreenHarness) AssertContains(t testing.TB, substr string)`
