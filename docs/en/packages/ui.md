# Package `ui`

Import path: `github.com/baibeicha/goatui/pkg/ui`

Package `ui` provides declarative layout containers (`Container`, `HBox`, `VBox`, `LayoutItem`), rich text primitives (`Span`, `Line`), UI components (`Card`, `Badge`, `StatCard`, `KeyHints`, `FormField`, `ScrollView`, `ButtonView`, `DividerView`), floating notifications (`ToastManager`), and a streaming CLI renderer (`RenderStream`).

## Types

### View

`type View interface` — base interface for any renderable UI component:
- `Draw(buf *buffer.Buffer, area buffer.Rect)`

Wrapper helpers:
- `Center(w, h int, child View) View`: Centers `child` of fixed or bounded size within the allocated area.
- `Pad(padding int, child View) View`: Creates an evenly padded view wrapping `child`.
- `Padding(top, right, bottom, left int, child View) View`: Creates a padded view wrapping `child`.

### ViewFunc

`type ViewFunc func(buf *buffer.Buffer, area buffer.Rect)` — allows a plain function to satisfy `View`:
- `(f ViewFunc) Draw(buf *buffer.Buffer, area buffer.Rect)`

### LayoutItem

Combines a `layout.Constraint` with a `View` component.

Fields:
- `Constraint layout.Constraint`
- `View View`

Constructors:
- `Auto(view View) LayoutItem`: Auto-flex item (`Flex(1)`).
- `Fixed(size int, view View) LayoutItem`: Exact cell count.
- `Flex(factor int, view View) LayoutItem`: Proportional stretch weight.
- `Percent(pct int, view View) LayoutItem`: Percentage (`0..100`) of available space.
- `Spacer(factor int) LayoutItem`: Empty expandable item.

### Container

Manages layout subdivision and renders child views. Has unexported fields.

Constructors & methods:
- `HBox(children ...LayoutItem) *Container`: Horizontal layout container (left to right).
- `VBox(children ...LayoutItem) *Container`: Vertical layout container (top to bottom).
- `(c *Container) Add(item LayoutItem) *Container`: Appends a child to the container.
- `(c *Container) Draw(buf *buffer.Buffer, area buffer.Rect)`

### Span

Represents a styled text fragment.

Fields:
- `Text string`
- `Style style.Style`

Constructors & methods:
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

Represents a single horizontal row of rich text composed of multiple `Span`s.

Fields:
- `Spans []Span`
- `Align buffer.Alignment`

Constructors & methods:
- `NewLine(spans ...Span) Line`
- `LineFromText(text string) Line`
- `(l Line) SetAlign(align buffer.Alignment) Line`
- `(l Line) Width() int`
- `(l Line) Draw(buf *buffer.Buffer, area buffer.Rect)`
- `(l Line) Render(buf *buffer.Buffer, x, y, maxW int)`
- `(l Line) ANSI() string`: Formats the line into an ANSI escape sequence string.

### Badge

Renders a styled status tag or pill. Has unexported fields.

- `NewBadge(text string, fg, bg cell.Color) *Badge`
- `(b *Badge) Draw(buf *buffer.Buffer, area buffer.Rect)`

### ButtonView & DividerView

- `ButtonView`: Embeds `*widgets.Button` to satisfy `ui.View`. Constructor: `NewButton(id, label string, onClick func()) *ButtonView`.
- `DividerView`: Embeds `*widgets.Divider` to satisfy `ui.View`. Constructor: `NewDivider(title string) *DividerView`.

### Card

Structured container with border, title, optional subtitle, content, and footer. Has unexported fields.

- `NewCard(title string, content View) *Card`
- `(c *Card) SetBackground(bg cell.Color) *Card`
- `(c *Card) SetBorder(b style.Border) *Card`
- `(c *Card) SetBorderColor(fg cell.Color) *Card`
- `(c *Card) SetHeaderColor(fg cell.Color) *Card`
- `(c *Card) SetSubtitle(sub string) *Card`
- `(c *Card) SetFooter(footer View) *Card`
- `(c *Card) Draw(buf *buffer.Buffer, area buffer.Rect)`

### StatCard

Displays a KPI/statistic with a label, value, and trend. Has unexported fields.

- `NewStatCard(title, value, trend string) *StatCard`
- `(s *StatCard) SetAccent(color cell.Color) *StatCard`
- `(s *StatCard) SetBackground(bg cell.Color) *StatCard`
- `(s *StatCard) SetBorderColor(color cell.Color) *StatCard`
- `(s *StatCard) SetUp(up bool) *StatCard`
- `(s *StatCard) Draw(buf *buffer.Buffer, area buffer.Rect)`

### FormField

Combines a label, an interactive `widgets.TextInput`, required indicator, and validation error/helper display. Has unexported fields.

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

### KeyHint & KeyHints

- `KeyHint struct { Key string; Desc string }`: Single keyboard shortcut mapping.
- `KeyHints`: Renders a horizontal row of keyboard shortcuts. Has unexported fields.
  - `NewKeyHints(hints ...KeyHint) *KeyHints`
  - `(kh *KeyHints) Add(key, desc string) *KeyHints`
  - `(kh *KeyHints) Hints() []KeyHint`
  - `(kh *KeyHints) Draw(buf *buffer.Buffer, area buffer.Rect)`

### ScrollView

Wraps a `View` with vertical scrolling, viewport clipping, and an optional scrollbar. Has unexported fields.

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

### ToastLevel, ToastItem & ToastManager

- `ToastLevel int`: `ToastInfo`, `ToastSuccess`, `ToastWarn`, `ToastError`.
- `ToastItem struct`: `ID string`, `Level ToastLevel`, `Title string`, `Message string`, `CreatedAt time.Time`, `Duration time.Duration`, `ExpiresAt time.Time`.
- `ToastManager`: Coordinates floating toast notifications with timer expirations. Has unexported fields.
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

Streaming console renderer for non-fullscreen CLI utilities, progress bars, animated spinners, and rich text output. Has unexported fields.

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
