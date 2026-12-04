# Package `style`

Import path: `github.com/baibeicha/goatui/pkg/style`

Package `style` provides an immutable fluent `Style` builder for colors, text modifiers, borders, padding, margins, alignment, word wrapping, and direct buffer rendering, along with box-drawing rune merging.

## Constants

Re-exported alignment constants from `buffer`:
- `AlignLeft = buffer.AlignLeft`
- `AlignCenter = buffer.AlignCenter`
- `AlignRight = buffer.AlignRight`
- `AlignTop = buffer.AlignTop`
- `AlignMiddle = buffer.AlignMiddle`
- `AlignBottom = buffer.AlignBottom`

## Variables

Predefined `Border` presets:
- `BorderNormal`: Single-line box drawing (`┌─┐│└─┘`).
- `BorderRounded`: Rounded corners (`╭─╮│╰─╯`).
- `BorderThick`: Heavy box drawing (`┏━┓┃┗━┛`).
- `BorderDouble`: Double-line box drawing (`╔═╗║╚═╝`).
- `BorderASCII`: Standard ASCII (`+-+|+-+`).
- `BorderBlock`: Full block characters (`█`).

## Functions

- `MergeBoxRunes(existing, incoming rune) rune`: Combines two overlapping box-drawing characters into an appropriate junction character (e.g., `'│'` + `'─'` returns `'┼'`).

## Types

### Type Aliases

- `AlignHorizontal = buffer.Alignment`
- `AlignVertical = buffer.VerticalAlignment`
- `Alignment = buffer.Alignment`
- `VerticalAlignment = buffer.VerticalAlignment`

### Border

Defines the characters used for drawing rectangular borders.

Fields:
- `Top rune`
- `Bottom rune`
- `Left rune`
- `Right rune`
- `TopLeft rune`
- `TopRight rune`
- `BottomLeft rune`
- `BottomRight rune`

### Style

Immutable fluent builder for text styling and direct buffer drawing. Has unexported fields.

Constructor:
- `NewStyle() Style`: Creates a default empty style.

Builder methods (return a modified copy of `Style`):
- `Foreground(c cell.Color) Style`
- `Background(c cell.Color) Style`
- `Bold(v bool) Style`
- `Dim(v bool) Style`
- `Italic(v bool) Style`
- `Underline(v bool) Style`
- `Blink(v bool) Style`
- `Reverse(v bool) Style`
- `Hidden(v bool) Style`
- `Strikethrough(v bool) Style`
- `Border(b Border) Style`
- `BorderForeground(c cell.Color) Style`
- `BorderBackground(c cell.Color) Style`
- `Title(t string) Style`
- `Padding(top, right, bottom, left int) Style`
- `Margin(top, right, bottom, left int) Style`
- `Align(h AlignHorizontal, v AlignVertical) Style`
- `AlignHorizontal(h AlignHorizontal) Style`
- `AlignVertical(v AlignVertical) Style`
- `AlignLeft() Style`
- `AlignCenter() Style`
- `AlignRight() Style`
- `AlignTop() Style`
- `AlignMiddle() Style`
- `AlignBottom() Style`
- `WordWrap(v bool) Style`

Getters and rendering:
- `GetFg() cell.Color`
- `GetBg() cell.Color`
- `GetBorderFg() cell.Color`
- `GetBorderBg() cell.Color`
- `GetModifier() cell.Modifier`
- `GetTitle() string`
- `Draw(buf *buffer.Buffer, area buffer.Rect, text string)`: Renders styled text directly into `buf` within `area` without intermediate string allocations.
