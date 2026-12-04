# Пакет `terminal`

Путь импорта: `github.com/baibeicha/goatui/pkg/terminal`

Пакет `terminal` предоставляет эмулятор виртуального терминала (`VTerm`), кроссплатформенное управление PTY-сессиями (`PTYSession`, `StartShell`), трансляцию клавиш в VT (`KeyToVT`) и встраиваемый виджет `TerminalWidget`.

## Функции

- `KeyToVT(k input.Key) []byte`: Преобразует событие клавиатуры GoatUI в стандартные escape-последовательности VT/xterm.

## Типы

### PTYSession

`type PTYSession interface` — представляет активную интерактивную сессию псевдоконсоли:
- `io.Reader`
- `io.Writer`
- `io.Closer`
- `Resize(cols, rows int) error`
- `Wait() (*os.ProcessState, error)`
- `Process() *os.Process`

Конструктор:
- `StartShell(cwd string, cols, rows int) (PTYSession, error)`: Запускает интерактивную оболочку через PTY платформы (ConPTY на Windows с fallback на pipe; POSIX PTY на Unix).

### VTCell

Представляет одну стилизованную ячейку символа в сетке виртуального терминала.

Поля:
- `Char rune`
- `Fg cell.Color`
- `Bg cell.Color`
- `Attr cell.Modifier`

### VTerm

Эмулятор экрана виртуального терминала с декодированием ANSI escape-последовательностей. Содержит неэкспортируемые поля.

Поля:
- `Cols int`, `Rows int`
- `Screen [][]VTCell`, `Scrollback [][]VTCell`
- `MaxScrollback int`, `ScrollOffset int`
- `CursorX int`, `CursorY int`, `CursorVisible bool`
- `SavedX int`, `SavedY int`
- `TopMargin int`, `BottomMargin int`
- `CurFg cell.Color`, `CurBg cell.Color`, `CurAttr cell.Modifier`
- `DefFg cell.Color`, `DefBg cell.Color`

Конструктор и методы:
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

Оборачивает `VTerm` и опциональную `PTYSession` в отрисовываемый и фокусируемый UI-виджет. Содержит неэкспортируемые поля.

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
