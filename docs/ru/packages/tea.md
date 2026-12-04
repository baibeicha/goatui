# Пакет `tea`

Путь импорта: `github.com/baibeicha/goatui/pkg/tea`

Пакет `tea` реализует среду выполнения The Elm Architecture (TEA) для терминальных приложений: `Model`, `Msg`, `Cmd`, `Program`, `Frame`, `FrameArena` и `FocusManager`.

## Типы

### Msg

`type Msg any` — представляет любое событие обновления состояния в The Elm Architecture.

Вспомогательная функция:
- `Quit() Msg`: Возвращает `QuitMsg` для остановки цикла программы.

### Встроенные сообщения

- `QuitMsg struct{}`: Запрашивает корректное завершение цикла событий программы.
- `WindowSizeMsg struct { Width int; Height int }`: Уведомляет об изменении размера окна терминала.
- `KeyMsg struct { input.Key }`: Обёртка над событием клавиатуры.
- `MouseMsg struct { input.Mouse }`: Обёртка над событием мыши с координатами и действием.
- `HitMsg struct { Target spatial.HitTarget; Mouse input.Mouse }`: Генерируется при пересечении события мыши с интерактивной областью в `SpatialMap`.
  - `(h HitMsg) ID() string`: Возвращает идентификатор зарегистрированной цели.
  - `(h HitMsg) IsLeftClick() bool`: Возвращает `true`, если событие вызвано нажатием левой кнопки мыши.
- `PasteMsg struct { Text string }`: Содержит текст, вставленный из буфера обмена ОС.
- `FocusMsg struct{}`: Указывает, что окно терминала получило фокус.
- `BlurMsg struct{}`: Указывает, что окно терминала потеряло фокус.
- `KittyModeMsg struct { Flags int }`: Указывает, что терминал подтвердил поддержку протокола клавиатуры Kitty.

### Cmd

`type Cmd func() Msg` — асинхронная команда, возвращающая `Msg` по завершении.

Комбинаторы:
- `Batch(cmds ...Cmd) Cmd`: Объединяет несколько команд для параллельного выполнения.
- `Sequence(cmds ...Cmd) Cmd`: Выполняет команды последовательно в отдельной горутине.
- `Tick(d time.Duration, fn func(t time.Time) Msg) Cmd`: Возвращает `Cmd`, отправляющую сообщение от `fn` спустя длительность `d`.

### Model

`type Model interface` — интерфейс, реализуемый приложениями на базе The Elm Architecture.

Методы:
- `Init() Cmd`: Возвращает начальную команду при запуске программы.
- `Update(msg Msg) (Model, Cmd)`: Обрабатывает сообщение и возвращает обновлённую модель и опциональную команду.
- `View(frame *Frame)`: Отрисовывает состояние приложения напрямую в буфер `Frame`.

### Frame

Инкапсулирует холст отрисовки, временную арену и реестр пространственных взаимодействий для одного кадра.

Поля:
- `Buffer *buffer.Buffer`
- `Spatial *spatial.SpatialMap`
- `Arena *FrameArena`
- `CursorVisible bool`
- `CursorX int`
- `CursorY int`
- `CursorShape int`

Методы:
- `(f *Frame) Area() buffer.Rect`: Возвращает полную рабочую область экрана текущего кадра.
- `(f *Frame) HideCursor()`: Скрывает аппаратный курсор терминала в текущем кадре.
- `(f *Frame) ShowCursor(x, y int, shape int)`: Задаёт позицию аппаратного курсора и форму DECSCUSR для текущего кадра.
- `(f *Frame) RegisterHit(id string, area buffer.Rect, zIndex int, userData any)`: Регистрирует интерактивную область для автоматического hit-тестирования мыши.
- `(f *Frame) HitTest(x, y int) (spatial.HitTarget, bool)`: Проверяет, пересекают ли координаты `(x, y)` какой-либо зарегистрированный компонент кадра.

### FrameArena

Предоставляет временное хранилище без аллокаций для расчётов макета, срезов и буферов во время отрисовки кадра. Содержит неэкспортируемые поля.

Конструктор:
- `NewFrameArena(initialRects, initialBytes int) *FrameArena`: Выделяет арену с начальными ёмкостями.

Методы:
- `(a *FrameArena) AllocBytes(n int) []byte`: Возвращает срез из `n` байт из арены.
- `(a *FrameArena) AllocRects(n int) []buffer.Rect`: Возвращает срез из `n` структур `Rect` из арены, расширяясь только при превышении ёмкости.
- `(a *FrameArena) Reset()`: Сбрасывает смещения арены в ноль.

### Focusable

`type Focusable interface` — представляет UI-компонент, способный получать и терять фокус клавиатуры.

Методы:
- `Focus()`
- `Blur()`
- `Focused() bool`

### FocusManager

Координирует обход фокуса клавиатуры по упорядоченному списку элементов `Focusable`. Содержит неэкспортируемые поля.

Конструктор:
- `NewFocusManager(items ...Focusable) *FocusManager`: Создаёт `FocusManager` с опциональными элементами `Focusable` (первый не-nil элемент получает фокус по умолчанию).

Методы:
- `(fm *FocusManager) Register(items ...Focusable)`: Добавляет элементы `Focusable` (nil игнорируются; фокусирует первый, если фокус ещё не установлен).
- `(fm *FocusManager) SetItems(items ...Focusable)`: Заменяет управляемый список, сохраняя фокус на текущем элементе, если он остался в новом списке.
- `(fm *FocusManager) Next() Focusable`: Перемещает фокус на следующий элемент с циклическим переходом.
- `(fm *FocusManager) Prev() Focusable`: Перемещает фокус на предыдущий элемент с циклическим переходом.
- `(fm *FocusManager) FocusIndex(index int) bool`: Перемещает фокус напрямую на `index`; возвращает `false` при выходе за границы.
- `(fm *FocusManager) Focused() Focusable`: Возвращает текущий сфокусированный элемент или `nil`.
- `(fm *FocusManager) Index() int`: Возвращает индекс текущего сфокусированного элемента или `-1`.
- `(fm *FocusManager) Len() int`: Возвращает количество зарегистрированных элементов `Focusable`.

### Program

Запускает главный цикл событий для `Model`. Содержит неэкспортируемые поля.

Конструктор:
- `NewProgram(initial Model, opts ...ProgramOption) *Program`: Инициализирует новую программу TEA с опциями.

Методы:
- `(p *Program) Run(ctx ...context.Context) (Model, error)`: Выполняет цикл событий до завершения. При необработанной панике перед повторным выбросом выполняются хуки восстановления терминала.
- `(p *Program) Send(msg Msg)`: Отправляет сообщение в цикл событий программы из любой горутины.
- `(p *Program) Quit()`: Завершает цикл событий программы.

### ProgramOption

`type ProgramOption func(*Program)` — настраивает среду выполнения программы.

Опции:
- `WithDriver(d driver.Driver) ProgramOption`: Задаёт пользовательский драйвер терминала (например, `testkit.MockDriver`).
- `WithFPS(fps int) ProgramOption`: Ограничивает частоту кадров при `fps > 0`; значение `<= 0` отключает ограничение.
- `WithCatchCtrlC(catch bool) ProgramOption`: Определяет, отправляет ли `Ctrl+C` сообщение `KeyMsg` или немедленно останавливает программу.
- `WithKittyKeyboard(flags ...int) ProgramOption`: Включает или настраивает флаги протокола клавиатуры Kitty (по умолчанию `input.KittyModeDisambiguateEscapeCodes`).
- `WithoutKittyKeyboard() ProgramOption`: Отключает согласование протокола клавиатуры Kitty.
