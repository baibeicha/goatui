# Package `cell`

Import path: `github.com/baibeicha/goatui/pkg/core/cell`

Package `cell` defines the 16-byte cache-aligned terminal cell representation, color models (Default, ANSI 16, ANSI 256, 24-bit RGB), and text style modifier bitflags.

## Constants

- `ClusterFlag rune = 1 << 30`: Set on `Cell.Rune` when the `Rune` field holds an index into the buffer's grapheme cluster table rather than a single Unicode code point.

### ColorType

`type ColorType uint8` — indicates the color representation format.

- `ColorDefault ColorType = 0`
- `ColorANSI16 ColorType = 1`
- `ColorANSI256 ColorType = 2`
- `ColorRGB ColorType = 3`

### Modifier

`type Modifier uint8` — bitmask of text style attributes.

- `AttrNone Modifier = 0`
- `AttrBold Modifier = 1 << 0`
- `AttrDim Modifier = 1 << 1`
- `AttrItalic Modifier = 1 << 2`
- `AttrUnderline Modifier = 1 << 3`
- `AttrBlink Modifier = 1 << 4`
- `AttrReverse Modifier = 1 << 5`
- `AttrHidden Modifier = 1 << 6`
- `AttrStrikethrough Modifier = 1 << 7`

## Variables

### Standard ANSI Colors

Predefined 16 standard ANSI colors (`Color`):
- `Black = ANSI16(0)`
- `Red = ANSI16(1)`
- `Green = ANSI16(2)`
- `Yellow = ANSI16(3)`
- `Blue = ANSI16(4)`
- `Magenta = ANSI16(5)`
- `Cyan = ANSI16(6)`
- `White = ANSI16(7)`
- `BrightBlack = ANSI16(8)` (Gray)
- `BrightRed = ANSI16(9)`
- `BrightGreen = ANSI16(10)`
- `BrightYellow = ANSI16(11)`
- `BrightBlue = ANSI16(12)`
- `BrightMagenta = ANSI16(13)`
- `BrightCyan = ANSI16(14)`
- `BrightWhite = ANSI16(15)`

### BlankCell

- `BlankCell Cell`: Default empty cell (`Rune: ' '`, `Width: 1`, `Modifier: AttrNone`, `FgType: ColorDefault`, `BgType: ColorDefault`).

## Types

### Cell

16-byte cache-aligned structure representing a single terminal grid cell. Four `Cell` values fit in a 64-byte CPU L1 cache line.

Fields:
- `Rune rune`: Unicode code point or grapheme cluster index (when `ClusterFlag` is set).
- `Width uint8`: Visual cell width (`0` = continuation, `1` = normal, `2` = wide).
- `Modifier Modifier`: Style attribute bitmask.
- `FgType ColorType`: Foreground color model.
- `BgType ColorType`: Background color model.
- `Fg uint32`: Foreground color value (`0x00RRGGBB` for `ColorRGB`, or palette index `0..255`).
- `Bg uint32`: Background color value (`0x00RRGGBB` for `ColorRGB`, or palette index `0..255`).

Functions and methods:
- `NewCell(r rune, width uint8) Cell`: Creates a cell with the given rune and visual width, using default colors and no modifiers.
- `(c Cell) ClusterID() uint32`: Returns the cluster table index when `c` is a grapheme cluster.
- `(c Cell) Equal(other Cell) bool`: Returns `true` if two cells have identical content and styling.
- `(c Cell) IsCluster() bool`: Returns `true` if `c` references an interned multi-rune grapheme cluster.
- `(c *Cell) Reset()`: Resets the cell to `BlankCell`.

### Color

Represents a terminal foreground or background color.

Fields:
- `Type ColorType`: Color model.
- `Value uint32`: `0x00RRGGBB` for `ColorRGB`; `0..255` for ANSI palettes.

Constructors:
- `DefaultColor() Color`: Returns the terminal default color.
- `ANSI16(idx uint8) Color`: Returns a standard 16-color ANSI color (`0..15`).
- `Color16(idx uint8) Color`: Alias for `ANSI16`.
- `ANSI256(idx uint8) Color`: Returns an extended 256-color palette index (`0..255`).
- `Color256(idx uint8) Color`: Alias for `ANSI256`.
- `RGB(r, g, b uint8) Color`: Returns a 24-bit TrueColor RGB color.
- `ColorHex(s string) Color`: Parses a hex string (`"#FF55AA"`, `"FF55AA"`, `"#F5A"`, or `"F5A"`) without heap allocations.

Methods:
- `(c Color) R() uint8`: Returns the red component for an RGB color.
- `(c Color) G() uint8`: Returns the green component for an RGB color.
- `(c Color) B() uint8`: Returns the blue component for an RGB color.
- `(c Color) IsDefault() bool`: Returns `true` if the color is `ColorDefault`.
- `(c Color) To16() Color`: Downsamples any color to the nearest of the 16 standard ANSI colors using Euclidean RGB distance.
- `(c Color) To256() Color`: Downsamples a TrueColor RGB color to the nearest 256-color ANSI palette index.

### Modifier Methods

- `(m *Modifier) Add(attr Modifier)`: Sets the given attribute flag(s).
- `(m Modifier) Has(attr Modifier) bool`: Returns `true` if `m` contains `attr`.
- `(m *Modifier) Remove(attr Modifier)`: Clears the given attribute flag(s).
