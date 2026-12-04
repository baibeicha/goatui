# Пакет `testkit`

Путь импорта: `github.com/baibeicha/goatui/pkg/testkit`

Пакет `testkit` предоставляет инструменты для headless-тестирования: `MockDriver` для симуляции ввода/вывода терминала в памяти и `ScreenHarness` для декодирования и проверок отрендеренного ANSI-вывода.

## Типы

### MockDriver

Драйвер терминала в памяти, реализующий `driver.Driver`. Содержит неэкспортируемые поля.

Конструктор:
- `NewMockDriver(width, height int) *MockDriver`

Методы `driver.Driver`:
- `(m *MockDriver) Init() error`
- `(m *MockDriver) Close() error`
- `(m *MockDriver) Size() (int, int, error)`
- `(m *MockDriver) Events() <-chan input.Event`
- `(m *MockDriver) Writer() io.Writer`
- `(m *MockDriver) Flush() error`

Вспомогательные методы для тестов:
- `(m *MockDriver) SendKey(kt input.KeyType, r rune, mod cell.Modifier)`
- `(m *MockDriver) SendRune(r rune)`
- `(m *MockDriver) SendText(s string)`
- `(m *MockDriver) SendMouse(x, y int, btn input.MouseButton, act input.MouseAction, mod cell.Modifier)`
- `(m *MockDriver) SendResize(width, height int)`
- `(m *MockDriver) OutBytes() []byte`
- `(m *MockDriver) OutString() string`
- `(m *MockDriver) ClearOut()`

### ScreenHarness

Оборачивает `terminal.VTerm` для захвата, декодирования и проверки отрендеренного ANSI-вывода в headless-тестах. Содержит неэкспортируемые поля.

Конструктор:
- `NewScreenHarness(width, height int) *ScreenHarness`

Методы:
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
