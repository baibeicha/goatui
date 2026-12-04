# Package `widgets`

Import path: `github.com/baibeicha/goatui/pkg/widgets`

Package `widgets` provides interactive and data-visualization terminal UI widgets: buttons, checkboxes, radio groups, selects, sliders, text inputs, text areas, tabs, trees, virtual lists, virtual tables, data grids, gauges, sparklines, histograms, braille canvases, spinners, dividers, markdown renderers, and color pickers.

## Constants & Variables

- Alignment constants re-exported from `buffer`: `AlignLeft`, `AlignCenter`, `AlignRight`.
- `Alignment = buffer.Alignment`.
- `TableBorderRounded`, `TableBorderNormal`, `TableBorderDouble`, `TableBorderMinimal`: Predefined `TableBorder` presets.

## Helper Functions

- `CheckboxMarkers(s CheckboxStyle) (checked, unchecked, indeterminate string)`
- `RadioMarkers(s RadioStyle) (selected, unselected string)`
- `HSVToRGB(h, s, v float64) cell.Color`
- `RGBToHSV(r, g, b uint8) (h, s, v float64)`
- `HexToRGBColor(hexStr string) (cell.Color, bool)`
- `RenderCellText(buf *buffer.Buffer, cellRect buffer.Rect, text string, align Alignment, fg, bg cell.Color, mod cell.Modifier)`

## Types

### Button, ButtonState, ButtonVariant

- `ButtonState int`: `ButtonNormal`, `ButtonHover`, `ButtonFocused`, `ButtonPressed`, `ButtonDisabled`.
- `ButtonVariant int`: `ButtonVariantDefault`, `ButtonVariantPrimary`, `ButtonVariantDanger`, `ButtonVariantGhost`.
- `Button`: Interactive clickable/focusable button.
  - `NewButton(id, label string, onClick func()) *Button`

### Checkbox, CheckboxGroup, CheckboxItem, CheckboxStyle

- `CheckboxStyle int`: `CheckboxBrackets`, `CheckboxUnicode`, `CheckboxASCII`.
- `Checkbox`: Interactive tri-state/boolean checkbox.
  - `NewCheckbox(id, label string, checked bool) *Checkbox`
- `CheckboxItem struct`: Item in a `CheckboxGroup`.
- `CheckboxGroup`: Group of checkboxes with keyboard/mouse navigation.
  - `NewCheckboxGroup(items ...CheckboxItem) *CheckboxGroup`

### RadioButton, RadioGroup, RadioItem, RadioStyle

- `RadioStyle int`: `RadioCircle`, `RadioParens`, `RadioBrackets`.
- `RadioButton`: Single radio button.
  - `NewRadioButton(id, label string, selected bool) *RadioButton`
- `RadioItem struct`: Item in a `RadioGroup`.
- `RadioGroup`: Mutually exclusive radio button group.
  - `NewRadioGroup(items ...RadioItem) *RadioGroup`

### Select & SelectItem

- `SelectItem struct`: Option entry for `Select`.
- `Select`: Dropdown selection widget with overlay menu.
  - `NewSelect(id, label string, items ...SelectItem) *Select`

### Slider

- `Slider`: Interactive numeric range slider.
  - `NewSlider(id, label string, minVal, maxVal, initial float64) *Slider`

### TextInput, EchoMode & TextArea

- `EchoMode uint8`: `EchoNormal`, `EchoPassword`, `EchoNone`.
- `TextInput`: Single-line text input with cursor, selection, clipboard, and validation.
  - `NewTextInput() *TextInput`
- `TextArea`: Multi-line text editor with scrolling and cursor navigation.
  - `NewTextArea() *TextArea`

### Tabs & TabItem

- `TabItem struct`: Tab entry with title and optional content/ID.
- `Tabs`: Horizontal tab bar with keyboard/mouse switching.
  - `NewTabs(items ...TabItem) *Tabs`

### TreeView & TreeNode

- `TreeNode struct`: Hierarchical tree node with children and expand/collapse state.
- `TreeView`: Interactive collapsible tree view.
  - `NewTreeView(roots ...*TreeNode) *TreeView`

### VirtualList & ItemRenderer

- `ItemRenderer func(buf *buffer.Buffer, area buffer.Rect, index int, selected bool)`
  - `DefaultTextRenderer(items []string, selFg, selBg cell.Color) ItemRenderer`
  - `DefaultAlignedTextRenderer(items []string, align buffer.Alignment, selFg, selBg cell.Color) ItemRenderer`
- `VirtualList`: High-performance virtualized scrollable list.
  - `NewVirtualList(totalItems int, renderer ItemRenderer) *VirtualList`

### VirtualTable, TableColumn, TableBorder, TableRowRenderer, TableCellRenderer

- `TableBorder struct`: Border characters for tables.
- `TableColumn struct`: Column definition (title, width/constraint, alignment).
- `TableRowRenderer func(buf *buffer.Buffer, cols []TableColumn, area buffer.Rect, rowIndex int, selected bool)`
- `TableCellRenderer func(buf *buffer.Buffer, col TableColumn, cellRect buffer.Rect, rowIndex int, selected bool) bool`
- `VirtualTable`: Virtualized scrollable table.
  - `NewTable(cols []TableColumn) *VirtualTable`
  - `NewVirtualTable(cols []TableColumn, totalRows int, renderer TableRowRenderer) *VirtualTable`

### DataGridWidget, DataGridColumn, DataGridTheme

- `DataGridColumn struct`: Column metadata for `DataGridWidget`.
- `DataGridTheme struct`: Color/border theme for `DataGridWidget`.
  - `DefaultDataGridTheme() DataGridTheme`
- `DataGridWidget`: Interactive data grid with sorting, filtering, and cell selection.
  - `NewDataGridWidget(tableName string, cols []DataGridColumn, rows [][]string) *DataGridWidget`

### Gauge, Sparkline, Histogram, BrailleCanvas

- `Gauge`: Progress bar / gauge widget.
  - `NewGauge() *Gauge`
- `Sparkline`: Compact inline time-series chart.
  - `NewSparkline(data []float64) *Sparkline`
- `HistogramBar struct`: Bar entry for `Histogram`.
- `Histogram`: Vertical/horizontal bar chart.
  - `NewHistogram(bars ...HistogramBar) *Histogram`
- `BrailleCanvas`: Sub-cell 2x4 Braille drawing canvas.
  - `NewBrailleCanvas(widthCells, heightCells int) *BrailleCanvas`

### Spinner, SpinnerType & Divider

- `SpinnerType int`: `SpinnerDots`, `SpinnerLine`, `SpinnerPulse`, etc.
- `Spinner`: Animated loading indicator.
  - `NewSpinner(sType SpinnerType, label string) *Spinner`
- `Divider`: Horizontal or vertical separator line.
  - `NewHorizontalDivider(title string) *Divider`
  - `NewVerticalDivider() *Divider`

### MarkdownRenderer, MarkdownStyle, MarkdownLineKind, FormattedMdLine

- `MarkdownLineKind int`: `MdText`, `MdHeading1`, etc.
- `FormattedMdLine struct`: Parsed/styled markdown line.
- `MarkdownStyle struct`: Styling configuration for markdown rendering.
  - `DefaultMarkdownStyle() MarkdownStyle`
- `MarkdownRenderer`: Renders Markdown text into terminal cells.
  - `NewMarkdownRenderer(rawText string) *MarkdownRenderer`

### ColorPickerModal & ColorPickerTheme

- `ColorPickerTheme struct`: Theme for `ColorPickerModal`.
  - `DefaultColorPickerTheme() ColorPickerTheme`
- `ColorPickerModal`: Interactive HSV/RGB/Hex color picker modal.
  - `NewColorPickerModal() *ColorPickerModal`
