# Пакет `renderer`

Путь импорта: `github.com/baibeicha/goatui/pkg/core/renderer`

Пакет `renderer` реализует двойную буферизацию вывода в терминал с посимвольным сравнением изменённых ячеек, минимизацией ANSI/SGR-последовательностей, управлением аппаратным курсором и синхронизированным выводом (Mode 2026).

## Типы

### CursorShape

`type CursorShape int` — определяет форму аппаратного курсора терминала через последовательности DECSCUSR.

Константы:
- `CursorDefault CursorShape = 0`
- `CursorBlinkBlock CursorShape = 1`
- `CursorSteadyBlock CursorShape = 2`
- `CursorBlinkUnderline CursorShape = 3`
- `CursorSteadyUnderline CursorShape = 4`
- `CursorBlinkBar CursorShape = 5`
- `CursorSteadyBar CursorShape = 6`

### Renderer

Управляет рендерингом с двойной буферизацией. Содержит неэкспортируемые поля.

Конструктор:
- `NewRenderer(width, height int) *Renderer`: Инициализирует рендерер с двойной буферизацией для указанных размеров.

Методы:
- `(r *Renderer) Back() *buffer.Buffer`: Возвращает задний буфер для записи, в который рисуют модели и виджеты.
- `(r *Renderer) Front() *buffer.Buffer`: Возвращает текущий отображаемый передний буфер.
- `(r *Renderer) HideCursor()`: Скрывает аппаратный курсор терминала в текущем кадре.
- `(r *Renderer) ShowCursor(x, y int, shape CursorShape)`: Задаёт позицию аппаратного курсора и его форму DECSCUSR в текущем кадре.
- `(r *Renderer) SetSynchronized(enabled bool)`: Включает или отключает обрамление синхронизированного вывода Mode 2026.
- `(r *Renderer) Resize(width, height int)`: Изменяет размер обоих буферов (переднего и заднего).
- `(r *Renderer) Render(out io.Writer) error`: Сравнивает задний буфер с передним, формирует оптимизированные ANSI-последовательности во внутреннем переиспользуемом буфере, записывает их в `out` и синхронизирует передний буфер с задним.
