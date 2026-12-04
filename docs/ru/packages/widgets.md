# Пакет `widgets`

Путь импорта: `github.com/baibeicha/goatui/pkg/widgets`

Пакет `widgets` предоставляет интерактивные и визуализационные виджеты терминального UI: кнопки, флажки, переключатели, выпадающие списки, слайдеры, поля ввода, многострочные редакторы, вкладки, деревья, виртуализированные списки и таблицы, таблицы данных, индикаторы прогресса, спарклайны, гистограммы, холсты Брайля, спиннеры, разделители, рендерер Markdown и палитру выбора цвета.

## Константы и переменные

- Константы выравнивания из `buffer`: `AlignLeft`, `AlignCenter`, `AlignRight`.
- `Alignment = buffer.Alignment`.
- `TableBorderRounded`, `TableBorderNormal`, `TableBorderDouble`, `TableBorderMinimal`: Предопределённые пресеты `TableBorder`.

## Вспомогательные функции

- `CheckboxMarkers(s CheckboxStyle) (checked, unchecked, indeterminate string)`
- `RadioMarkers(s RadioStyle) (selected, unselected string)`
- `HSVToRGB(h, s, v float64) cell.Color`
- `RGBToHSV(r, g, b uint8) (h, s, v float64)`
- `HexToRGBColor(hexStr string) (cell.Color, bool)`
- `RenderCellText(buf *buffer.Buffer, cellRect buffer.Rect, text string, align Alignment, fg, bg cell.Color, mod cell.Modifier)`

## Типы

### Button, ButtonState, ButtonVariant

- `ButtonState int`: `ButtonNormal`, `ButtonHover`, `ButtonFocused`, `ButtonPressed`, `ButtonDisabled`.
- `ButtonVariant int`: `ButtonVariantDefault`, `ButtonVariantPrimary`, `ButtonVariantDanger`, `ButtonVariantGhost`.
- `Button`: Интерактивная кнопка.
  - `NewButton(id, label string, onClick func()) *Button`

### Checkbox, CheckboxGroup, CheckboxItem, CheckboxStyle

- `CheckboxStyle int`: `CheckboxBrackets`, `CheckboxUnicode`, `CheckboxASCII`.
- `Checkbox`: Интерактивный флажок.
  - `NewCheckbox(id, label string, checked bool) *Checkbox`
- `CheckboxItem struct`: Элемент `CheckboxGroup`.
- `CheckboxGroup`: Группа флажков с навигацией клавиатурой и мышью.
  - `NewCheckboxGroup(items ...CheckboxItem) *CheckboxGroup`

### RadioButton, RadioGroup, RadioItem, RadioStyle

- `RadioStyle int`: `RadioCircle`, `RadioParens`, `RadioBrackets`.
- `RadioButton`: Одиночный переключатель.
  - `NewRadioButton(id, label string, selected bool) *RadioButton`
- `RadioItem struct`: Элемент `RadioGroup`.
- `RadioGroup`: Группа взаимоисключающих переключателей.
  - `NewRadioGroup(items ...RadioItem) *RadioGroup`

### Select и SelectItem

- `SelectItem struct`: Элемент выпадающего списка `Select`.
- `Select`: Выпадающий список с оверлейным меню.
  - `NewSelect(id, label string, items ...SelectItem) *Select`

### Slider

- `Slider`: Интерактивный числовой слайдер.
  - `NewSlider(id, label string, minVal, maxVal, initial float64) *Slider`

### TextInput, EchoMode и TextArea

- `EchoMode uint8`: `EchoNormal`, `EchoPassword`, `EchoNone`.
- `TextInput`: Однострочное поле ввода с курсором, выделением, буфером обмена и валидацией.
  - `NewTextInput() *TextInput`
- `TextArea`: Многострочный текстовый редактор с прокруткой и навигацией.
  - `NewTextArea() *TextArea`

### Tabs и TabItem

- `TabItem struct`: Элемент вкладки.
- `Tabs`: Горизонтальная панель вкладок с переключением клавиатурой и мышью.
  - `NewTabs(items ...TabItem) *Tabs`

### TreeView и TreeNode

- `TreeNode struct`: Узел иерархического дерева.
- `TreeView`: Интерактивное сворачиваемое дерево.
  - `NewTreeView(roots ...*TreeNode) *TreeView`

### VirtualList и ItemRenderer

- `ItemRenderer func(buf *buffer.Buffer, area buffer.Rect, index int, selected bool)`
  - `DefaultTextRenderer(items []string, selFg, selBg cell.Color) ItemRenderer`
  - `DefaultAlignedTextRenderer(items []string, align buffer.Alignment, selFg, selBg cell.Color) ItemRenderer`
- `VirtualList`: Высокопроизводительный виртуализированный прокручиваемый список.
  - `NewVirtualList(totalItems int, renderer ItemRenderer) *VirtualList`

### VirtualTable, TableColumn, TableBorder, TableRowRenderer, TableCellRenderer

- `TableBorder struct`: Символы рамки таблицы.
- `TableColumn struct`: Описание столбца (заголовок, ширина/ограничение, выравнивание).
- `TableRowRenderer func(buf *buffer.Buffer, cols []TableColumn, area buffer.Rect, rowIndex int, selected bool)`
- `TableCellRenderer func(buf *buffer.Buffer, col TableColumn, cellRect buffer.Rect, rowIndex int, selected bool) bool`
- `VirtualTable`: Виртуализированная прокручиваемая таблица.
  - `NewTable(cols []TableColumn) *VirtualTable`
  - `NewVirtualTable(cols []TableColumn, totalRows int, renderer TableRowRenderer) *VirtualTable`

### DataGridWidget, DataGridColumn, DataGridTheme

- `DataGridColumn struct`: Метаданные столбца для `DataGridWidget`.
- `DataGridTheme struct`: Тема цветов и рамок для `DataGridWidget`.
  - `DefaultDataGridTheme() DataGridTheme`
- `DataGridWidget`: Интерактивная таблица данных с сортировкой, фильтрацией и выбором ячеек.
  - `NewDataGridWidget(tableName string, cols []DataGridColumn, rows [][]string) *DataGridWidget`

### Gauge, Sparkline, Histogram, BrailleCanvas

- `Gauge`: Индикатор прогресса.
  - `NewGauge() *Gauge`
- `Sparkline`: Компактный линейный график временных рядов.
  - `NewSparkline(data []float64) *Sparkline`
- `HistogramBar struct`: Столбец для `Histogram`.
- `Histogram`: Гистограмма.
  - `NewHistogram(bars ...HistogramBar) *Histogram`
- `BrailleCanvas`: Холст субпиксельной отрисовки (матрица Брайля 2x4 на ячейку).
  - `NewBrailleCanvas(widthCells, heightCells int) *BrailleCanvas`

### Spinner, SpinnerType и Divider

- `SpinnerType int`: `SpinnerDots`, `SpinnerLine`, `SpinnerPulse` и др.
- `Spinner`: Анимированный индикатор загрузки.
  - `NewSpinner(sType SpinnerType, label string) *Spinner`
- `Divider`: Горизонтальный или вертикальный разделитель.
  - `NewHorizontalDivider(title string) *Divider`
  - `NewVerticalDivider() *Divider`

### MarkdownRenderer, MarkdownStyle, MarkdownLineKind, FormattedMdLine

- `MarkdownLineKind int`: `MdText`, `MdHeading1` и др.
- `FormattedMdLine struct`: Разобранная и стилизованная строка Markdown.
- `MarkdownStyle struct`: Настройки стилизации Markdown.
  - `DefaultMarkdownStyle() MarkdownStyle`
- `MarkdownRenderer`: Рендерит Markdown-текст в ячейки терминала.
  - `NewMarkdownRenderer(rawText string) *MarkdownRenderer`

### ColorPickerModal и ColorPickerTheme

- `ColorPickerTheme struct`: Тема для `ColorPickerModal`.
  - `DefaultColorPickerTheme() ColorPickerTheme`
- `ColorPickerModal`: Интерактивное модальное окно выбора цвета (HSV/RGB/Hex).
  - `NewColorPickerModal() *ColorPickerModal`
