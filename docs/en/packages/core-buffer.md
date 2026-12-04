# Package `buffer`

Import path: `github.com/baibeicha/goatui/pkg/core/buffer`

Package `buffer` provides the 2D terminal cell grid (`Buffer`), rectangle geometry (`Rect`), Unicode display width calculation, text alignment, grapheme cluster interning, clipping, deferred overlays, and raw graphic command passthrough.

## Functions

- `RuneWidth(r rune) int`: Returns the terminal cell display width for `r` (`0` for non-spacing/combining marks, `1` for normal characters, `2` for East Asian Wide / Emoji characters).
- `StringWidth(s string) int`: Returns the total visual cell width of a UTF-8 string, treating multi-rune grapheme clusters (ZWJ sequences, combining marks, skin-tone modifiers) as a single visual glyph.

## Types

### Alignment

`type Alignment uint8` — horizontal text alignment.

Constants:
- `AlignLeft Alignment = iota`
- `AlignCenter`
- `AlignRight`

### VerticalAlignment

`type VerticalAlignment uint8` — vertical text alignment.

Constants:
- `AlignTop VerticalAlignment = iota`
- `AlignMiddle`
- `AlignBottom`

### Rect

2D integer rectangle in terminal screen coordinates.

Fields:
- `X int`
- `Y int`
- `Width int`
- `Height int`

Constructors and methods:
- `NewRect(x, y, w, h int) Rect`: Creates a `Rect` with position and size.
- `(r Rect) Area() int`: Returns the number of cells covered by the rectangle.
- `(r Rect) Bottom() int`: Returns `Y + Height`.
- `(r Rect) Clamp(x, y int) (int, int)`: Constrains `(x, y)` to lie inside the rectangle.
- `(r Rect) Contains(x, y int) bool`: Returns `true` if `(x, y)` is within bounds.
- `(r Rect) Inset(dx, dy int) Rect`: Shrinks (or expands if negative) the rectangle by horizontal and vertical amounts.
- `(r Rect) Intersection(other Rect) Rect`: Returns the overlapping rectangle between `r` and `other`.
- `(r Rect) IsEmpty() bool`: Returns `true` if `Width <= 0` or `Height <= 0`.
- `(r Rect) Right() int`: Returns `X + Width`.
- `(r Rect) Union(other Rect) Rect`: Returns the smallest rectangle enclosing both `r` and `other`.

### GraphicCommand

Represents a raw terminal graphic payload (Sixel, Kitty, iTerm2) anchored at cell coordinates `(X, Y)` spanning `Width x Height` cells.

Fields:
- `X int`
- `Y int`
- `Width int`
- `Height int`
- `Payload []byte`

### OverlayFunc

`type OverlayFunc func(buf *Buffer)` — deferred drawing function for rendering top-layer UI (popups, dropdowns, tooltips).

### Buffer

2D grid of terminal cells stored as a contiguous 1D slice for cache locality. Has unexported fields.

Constructor:
- `NewBuffer(width, height int) *Buffer`: Allocates a new `Buffer` with the given dimensions.

Dimensions and bounds:
- `(b *Buffer) Area() Rect`: Returns the bounding rectangle of the buffer.
- `(b *Buffer) Width() int`: Returns the buffer width in columns.
- `(b *Buffer) Height() int`: Returns the buffer height in rows.
- `(b *Buffer) InBounds(x, y int) bool`: Returns `true` if `(x, y)` is inside the buffer boundaries.
- `(b *Buffer) Index(x, y int) int`: Calculates the 1D slice index for `(x, y)`. Callers should verify `InBounds` beforehand.
- `(b *Buffer) Resize(width, height int)`: Resizes the buffer, reusing existing slice capacity when the new size fits.

Cell access and drawing:
- `(b *Buffer) Cell(x, y int) *cell.Cell`: Returns a pointer to the cell at `(x, y)`, or `nil` if out of bounds.
- `(b *Buffer) Cells() []cell.Cell`: Returns the underlying flat cell slice.
- `(b *Buffer) Set(x, y int, c cell.Cell)`: Places a cell at `(x, y)` if within bounds (and clip rect, if active).
- `(b *Buffer) SetRune(x, y int, r rune, fg, bg cell.Color, mod cell.Modifier)`: Places a rune at `(x, y)` with the specified colors and modifiers.
- `(b *Buffer) SetCluster(x, y int, cluster string, fg, bg cell.Color, mod cell.Modifier)`: Places a grapheme cluster at `(x, y)`. Single-rune strings are stored directly via `SetRune`.
- `(b *Buffer) SetString(x, y int, s string, fg, bg cell.Color, mod cell.Modifier) int`: Draws a UTF-8 string horizontally starting at `(x, y)`, clipped to buffer width. Returns the next X coordinate.
- `(b *Buffer) SetStringAligned(area Rect, s string, align Alignment, fg, bg cell.Color, mod cell.Modifier) int`: Draws a single line of text aligned horizontally inside `area`, with clipping and optional ellipsis. Returns the X coordinate where drawing finished.
- `(b *Buffer) DrawAlignedText(area Rect, s string, hAlign Alignment, vAlign VerticalAlignment, fg, bg cell.Color, mod cell.Modifier)`: Draws multiline text with horizontal and vertical alignment within `area`.
- `(b *Buffer) Fill(rect Rect, c cell.Cell)`: Fills `rect` with `c`.
- `(b *Buffer) Clear(rect Rect)`: Clears `rect` back to `BlankCell`.
- `(b *Buffer) Reset()`: Restores every cell to `BlankCell` and resets overlays, cluster table, graphic anchors, and dirty-row tracking.
- `(b *Buffer) ResetGen() uint64`: Returns a monotonic counter incremented on each `Reset`.

Clipping:
- `(b *Buffer) ClipRect() *Rect`: Returns the current clip rectangle or `nil`.
- `(b *Buffer) SetClip(r Rect)`: Sets the active clip rectangle.
- `(b *Buffer) ResetClip()`: Clears the active clip rectangle.

Grapheme clusters:
- `(b *Buffer) Cluster(id uint32) string`: Returns the multi-rune grapheme cluster string for `id`.
- `(b *Buffer) Clusters() []string`: Returns the interned grapheme cluster table for the current buffer state.
- `(b *Buffer) CopyClustersFrom(src *Buffer)`: Copies the grapheme cluster table from `src` into `b`, reusing capacity.
- `(b *Buffer) CopyFrom(src *Buffer)`: Copies all cells from another buffer with identical dimensions.

Dirty tracking, overlays, and graphics:
- `(b *Buffer) IsRowDirty(y int) bool`: Returns `true` if row `y` has been modified since the last `ClearDirty`, `Reset`, or `Resize`.
- `(b *Buffer) MarkRowDirty(y int)`: Marks row `y` as modified.
- `(b *Buffer) ClearDirty()`: Resets all row-dirty flags without allocating.
- `(b *Buffer) AddOverlay(fn OverlayFunc)`: Enqueues an overlay drawing function for the overlay pass.
- `(b *Buffer) HasOverlays() bool`: Returns `true` if there are pending overlay drawing functions.
- `(b *Buffer) RenderOverlays()`: Executes all queued overlay functions in order, bypassing any active clipping rectangle.
- `(b *Buffer) AddGraphic(cmd GraphicCommand)`: Enqueues a raw terminal graphic command for passthrough.
- `(b *Buffer) Graphics() []GraphicCommand`: Returns the queued raw graphic commands for the current frame.
