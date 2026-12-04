# Пакет `ui`

Путь импорта: `github.com/baibeicha/goatui/pkg/ui`

Пакет `ui` предоставляет декларативные контейнеры макета (`Container`, `HBox`, `VBox`, `LayoutItem`), примитивы форматированного текста (`Span`, `Line`), UI-компоненты (`Card`, `Badge`, `StatCard`, `KeyHints`, `FormField`, `ScrollView`, `ButtonView`, `DividerView`), всплывающие уведомления (`ToastManager`) и потоковый рендерер CLI (`RenderStream`).

## Типы

### View

`type View interface` — базовый интерфейс для любого отрисовываемого UI-компонента:
- `Draw(buf *buffer.Buffer, area buffer.Rect)`

Вспомогательные обёртки:
- `Center(w, h int, child View) View`: Центрирует `child` фиксированного или ограниченного размера внутри выделенной области.
- `Pad(padding int, child View) View`: Создаёт обёртку с равномерными отступами вокруг `child`.
- `Padding(top, right, bottom, left int, child View) View`: Создаёт обёртку с заданными отступами вокруг `child`.

### ViewFunc

`type ViewFunc func(buf *buffer.Buffer, area buffer.Rect)` — позволяет обычной функции реализовать интерфейс `View`:
- `(f ViewFunc) Draw(buf *buffer.Buffer, area buffer.Rect)`

### LayoutItem

Объединяет ограничение размера `layout.Constraint` с компонентом `View`.

Поля:
- `Constraint layout.Constraint`
- `View View`

Конструкторы:
- `Auto(view View) LayoutItem`: Автоматический flex-элемент (`Flex(1)`).
- `Fixed(size int, view View) LayoutItem`: Точное количество ячеек.
- `Flex(factor int, view View) LayoutItem`: Пропорциональный вес растяжения.
- `Percent(pct int, view View) LayoutItem`: Процент (`0..100`) от доступного пространства.
- `Spacer(factor int) LayoutItem`: Пустой расширяемый элемент.

### Container

Управляет разбиением макета и отрисовкой дочерних представлений. Содержит неэкспортируемые поля.

Конструкторы и методы:
- `HBox(children ...LayoutItem) *Container`: Горизонтальный контейнер (слева направо).
- `VBox(children ...LayoutItem) *Container`: Вертикальный контейнер (сверху вниз).
- `(c *Container) Add(item LayoutItem) *Container`: Добавляет дочерний элемент в контейнер.
- `(c *Container) Draw(buf *buffer.Buffer, area buffer.Rect)`

### Span

Представляет стилизованный фрагмент текста.

Поля:
- `Text string`
- `Style style.Style`

Конструкторы и методы:
- `NewSpan(text string, s style.Style) Span`
- `Text(text string) Span`
- `Bold(text string) Span`
- `Dim(text string) Span`
- `Italic(text string) Span`
- `Color(text string, fg cell.Color) Span`
- `Colored(text string, fg, bg cell.Color) Span`
- `Styled(text string, s style.Style) Span`
- `BadgeSpan(text string, fg, bg cell.Color) Span`
- `(s Span) Draw(buf *buffer.Buffer, area buffer.Rect)`
- `(s Span) Width() int`

### Line

Представляет одну горизонтальную строку форматированного текста из нескольких `Span`.

Поля:
- `Spans []Span`
- `Align buffer.Alignment`

Конструкторы и методы:
- `NewLine(spans ...Span) Line`
- `LineFromText(text string) Line`
- `(l Line) SetAlign(align buffer.Alignment) Line`
- `(l Line) Width() int`
- `(l Line) Draw(buf *buffer.Buffer, area buffer.Rect)`
- `(l Line) Render(buf *buffer.Buffer, x, y, maxW int)`
- `(l Line) ANSI() string`: Форматирует строку в ANSI escape-последовательность.

### Badge

Отрисовывает стилизованный тег или плашку статуса. Содержит неэкспортируемые поля.

- `NewBadge(text string, fg, bg cell.Color) *Badge`
- `(b *Badge) Draw(buf *buffer.Buffer, area buffer.Rect)`

### ButtonView и DividerView

- `ButtonView`: Встраивает `*widgets.Button` для реализации `ui.View`. Конструктор: `NewButton(id, label string, onClick func()) *ButtonView`.
- `DividerView`: Встраивает `*widgets.Divider` для реализации `ui.View`. Конструктор: `NewDivider(title string) *DividerView`.

### Card

Структурированный контейнер с рамкой, заголовком, опциональным подзаголовком, содержимым и подвалом. Содержит неэкспортируемые поля.

- `NewCard(title string, content View) *Card`
- `(c *Card) SetBackground(bg cell.Color) *Card`
- `(c *Card) SetBorder(b style.Border) *Card`
- `(c *Card) SetBorderColor(fg cell.Color) *Card`
- `(c *Card) SetHeaderColor(fg cell.Color) *Card`
- `(c *Card) SetSubtitle(sub string) *Card`
- `(c *Card) SetFooter(footer View) *Card`
- `(c *Card) Draw(buf *buffer.Buffer, area buffer.Rect)`

### StatCard

Отображает карточку KPI/статистики с меткой, значением и трендом. Содержит неэкспортируемые поля.

- `NewStatCard(title, value, trend string) *StatCard`
- `(s *StatCard) SetAccent(color cell.Color) *StatCard`
- `(s *StatCard) SetBackground(bg cell.Color) *StatCard`
- `(s *StatCard) SetBorderColor(color cell.Color) *StatCard`
- `(s *StatCard) SetUp(up bool) *StatCard`
- `(s *StatCard) Draw(buf *buffer.Buffer, area buffer.Rect)`

### FormField

Объединяет метку, интерактивный `widgets.TextInput`, индикатор обязательности и отображение ошибки валидации или подсказки. Содержит неэкспортируемые поля.

- `NewFormField(label string, input *widgets.TextInput) *FormField`
- `(ff *FormField) AddValidation(rules ...validation.Rule) *FormField`
- `(ff *FormField) Focus() *FormField`
- `(ff *FormField) Blur() *FormField`
- `(ff *FormField) Focused() bool`
- `(ff *FormField) HandleKey(k input.Key) bool`
- `(ff *FormField) HandleMouse(m tea.MouseMsg, area buffer.Rect) bool`
- `(ff *FormField) Input() *widgets.TextInput`
- `(ff *FormField) Label() string`
- `(ff *FormField) SetLabel(label string) *FormField`
- `(ff *FormField) SetLabelStyle(s style.Style) *FormField`
- `(ff *FormField) Required() bool`
- `(ff *FormField) SetRequired(req bool) *FormField`
- `(ff *FormField) HelperText() string`
- `(ff *FormField) SetHelperText(text string) *FormField`
- `(ff *FormField) SetHelperStyle(s style.Style) *FormField`
- `(ff *FormField) SetErrorStyle(s style.Style) *FormField`
- `(ff *FormField) Value() string`
- `(ff *FormField) SetValue(val string) *FormField`
- `(ff *FormField) Validate() validation.Result`
- `(ff *FormField) IsValid() bool`
- `(ff *FormField) ErrorMessage() string`
- `(ff *FormField) Draw(buf *buffer.Buffer, area buffer.Rect)`

### KeyHint и KeyHints

- `KeyHint struct { Key string; Desc string }`: Описание одного клавиатурного сокращения.
- `KeyHints`: Отрисовывает горизонтальную строку подсказок клавиш. Содержит неэкспортируемые поля.
  - `NewKeyHints(hints ...KeyHint) *KeyHints`
  - `(kh *KeyHints) Add(key, desc string) *KeyHints`
  - `(kh *KeyHints) Hints() []KeyHint`
  - `(kh *KeyHints) Draw(buf *buffer.Buffer, area buffer.Rect)`

### ScrollView

Оборачивает `View` с вертикальной прокруткой, отсечением области просмотра и опциональной полосой прокрутки. Содержит неэкспортируемые поля.

- `NewScrollView(content View) *ScrollView`
- `(sv *ScrollView) Content() View`
- `(sv *ScrollView) SetContent(content View) *ScrollView`
- `(sv *ScrollView) ContentHeight() int`
- `(sv *ScrollView) Offset() int`
- `(sv *ScrollView) ScrollBy(delta int) *ScrollView`
- `(sv *ScrollView) ScrollDown(lines int) *ScrollView`
- `(sv *ScrollView) ScrollUp(lines int) *ScrollView`
- `(sv *ScrollView) PageDown() *ScrollView`
- `(sv *ScrollView) PageUp() *ScrollView`
- `(sv *ScrollView) ScrollToTop() *ScrollView`
- `(sv *ScrollView) ScrollToBottom() *ScrollView`
- `(sv *ScrollView) SetShowScrollbar(show bool) *ScrollView`
- `(sv *ScrollView) SetScrollbarColors(track, thumb cell.Color) *ScrollView`
- `(sv *ScrollView) Draw(buf *buffer.Buffer, area buffer.Rect)`

### ToastLevel, ToastItem и ToastManager

- `ToastLevel int`: `ToastInfo`, `ToastSuccess`, `ToastWarn`, `ToastError`.
- `ToastItem struct`: `ID string`, `Level ToastLevel`, `Title string`, `Message string`, `CreatedAt time.Time`, `Duration time.Duration`, `ExpiresAt time.Time`.
- `ToastManager`: Управляет всплывающими уведомлениями с таймерами истечения. Содержит неэкспортируемые поля.
  - `NewToastManager(maxShow int) *ToastManager`
  - `(tm *ToastManager) Add(level ToastLevel, title, message string, duration ...time.Duration)`
  - `(tm *ToastManager) Info(title, message string)`
  - `(tm *ToastManager) Success(title, message string)`
  - `(tm *ToastManager) Warn(title, message string)`
  - `(tm *ToastManager) Error(title, message string)`
  - `(tm *ToastManager) Count() int`
  - `(tm *ToastManager) Toasts() []*ToastItem`
  - `(tm *ToastManager) Dismiss(index int) bool`
  - `(tm *ToastManager) DismissByID(id string) bool`
  - `(tm *ToastManager) Tick(now time.Time)`
  - `(tm *ToastManager) HandleClick(x, y int, screen buffer.Rect) bool`
  - `(tm *ToastManager) Draw(buf *buffer.Buffer, screen buffer.Rect)`

### RenderStream

Потоковый консольный рендерер для неполноэкранных CLI-утилит, индикаторов прогресса, спиннеров и форматированного текста. Содержит неэкспортируемые поля.

- `NewRenderStream(w io.Writer) *RenderStream`
- `(rs *RenderStream) SetWidth(w int) *RenderStream`
- `(rs *RenderStream) Println(a ...any)`
- `(rs *RenderStream) Printf(format string, a ...any)`
- `(rs *RenderStream) PrintLine(line Line)`
- `(rs *RenderStream) Progress(label string, ratio float64)`
- `(rs *RenderStream) Spinner(msg string, sp *widgets.Spinner)`
- `(rs *RenderStream) Done(msg string)`
- `(rs *RenderStream) Fail(msg string)`
- `(rs *RenderStream) ClearLine()`
