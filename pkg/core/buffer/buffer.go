package buffer

import (
	"unicode/utf8"

	"github.com/baibeicha/goatui/pkg/core/cell"
)

// OverlayFunc defines a deferred drawing function for rendering top-layer UI (popups, dropdowns, tooltips).
type OverlayFunc func(buf *Buffer)

// GraphicCommand represents a raw terminal graphic payload (Sixel, Kitty, iTerm2)
// anchored at cell coordinates (X, Y) spanning Width x Height cells.
type GraphicCommand struct {
	X       int
	Y       int
	Width   int
	Height  int
	Payload []byte
}

// Buffer is a 2D grid of terminal cells stored as a contiguous 1D slice.
// Flat memory layout maximizes CPU L1/L2 cache locality and eliminates pointer chasing.
type Buffer struct {
	cells     []cell.Cell
	area      Rect
	width     int
	height    int
	clipRect  *Rect
	overlays  []OverlayFunc
	clusters  []string
	dirtyRows []bool
	graphics  []GraphicCommand
	resetGen  uint64
}

// NewBuffer allocates a new Buffer with the given dimensions.
func NewBuffer(width, height int) *Buffer {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	total := width * height
	cells := make([]cell.Cell, total)
	for i := range cells {
		cells[i] = cell.BlankCell
	}
	return &Buffer{
		cells:     cells,
		area:      NewRect(0, 0, width, height),
		width:     width,
		height:    height,
		dirtyRows: make([]bool, height),
	}
}

// Area returns the bounding rectangle of the buffer.
func (b *Buffer) Area() Rect {
	return b.area
}

// SetClip sets the clip rectangle
func (b *Buffer) SetClip(r Rect) {
	b.clipRect = &r
}

// ResetClip clears the clip (sets to nil)
func (b *Buffer) ResetClip() {
	b.clipRect = nil
}

// ClipRect returns the current clip rect or nil
func (b *Buffer) ClipRect() *Rect {
	return b.clipRect
}

// Width returns the buffer's width in columns.
func (b *Buffer) Width() int {
	return b.width
}

// Height returns the buffer's height in rows.
func (b *Buffer) Height() int {
	return b.height
}

// Cells returns the underlying flat cell slice.
func (b *Buffer) Cells() []cell.Cell {
	return b.cells
}

// Resize resizes the buffer. If the new capacity fits in the existing slice,
// it reuses the memory without heap allocations.
func (b *Buffer) Resize(width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	if b.width == width && b.height == height {
		return
	}

	total := width * height
	if cap(b.cells) >= total {
		b.cells = b.cells[:total]
	} else {
		b.cells = make([]cell.Cell, total)
	}

	if cap(b.dirtyRows) >= height {
		b.dirtyRows = b.dirtyRows[:height]
	} else {
		b.dirtyRows = make([]bool, height)
	}

	b.width = width
	b.height = height
	b.area = NewRect(0, 0, width, height)
	b.Reset()
}

// Reset clears the buffer, restoring every cell to BlankCell and resetting
// overlays, cluster table, graphic anchors, and dirty-row tracking.
func (b *Buffer) Reset() {
	for i := range b.cells {
		b.cells[i] = cell.BlankCell
	}
	b.overlays = nil
	if len(b.clusters) > 0 {
		b.clusters = b.clusters[:0]
	}
	if len(b.graphics) > 0 {
		clear(b.graphics)
		b.graphics = b.graphics[:0]
	}
	clear(b.dirtyRows)
	b.resetGen++
}

// ClearDirty resets all row-dirty flags without allocating.
func (b *Buffer) ClearDirty() {
	clear(b.dirtyRows)
}

// IsRowDirty returns true if row y has been modified since the last ClearDirty/Reset/Resize.
func (b *Buffer) IsRowDirty(y int) bool {
	return y >= 0 && y < len(b.dirtyRows) && b.dirtyRows[y]
}

// MarkRowDirty marks row y as modified.
func (b *Buffer) MarkRowDirty(y int) {
	if y >= 0 && y < len(b.dirtyRows) {
		b.dirtyRows[y] = true
	}
}

// ResetGen returns a monotonic counter incremented on each Reset.
func (b *Buffer) ResetGen() uint64 {
	return b.resetGen
}

// Cluster returns the multi-rune grapheme cluster string for the given cluster ID.
func (b *Buffer) Cluster(id uint32) string {
	if int(id) < len(b.clusters) {
		return b.clusters[id]
	}
	return ""
}

// Clusters returns the interned grapheme cluster table for the current buffer state.
func (b *Buffer) Clusters() []string {
	return b.clusters
}

// CopyClustersFrom copies the grapheme cluster table from src into b, reusing capacity.
func (b *Buffer) CopyClustersFrom(src *Buffer) {
	if len(src.clusters) == 0 {
		if len(b.clusters) > 0 {
			b.clusters = b.clusters[:0]
		}
		return
	}
	b.clusters = append(b.clusters[:0], src.clusters...)
}

// AddGraphic enqueues a raw terminal graphic command (Sixel/Kitty/iTerm2) for passthrough.
func (b *Buffer) AddGraphic(cmd GraphicCommand) {
	if len(cmd.Payload) == 0 {
		return
	}
	b.graphics = append(b.graphics, cmd)
}

// Graphics returns the queued raw graphic commands for the current frame.
func (b *Buffer) Graphics() []GraphicCommand {
	return b.graphics
}

func (b *Buffer) internCluster(cluster string) uint32 {
	id := uint32(len(b.clusters))
	b.clusters = append(b.clusters, cluster)
	return id
}

// clearWideOrphanAt cleans up the paired half of an existing wide character at (x, y)
// before (x, y) is overwritten.
func (b *Buffer) clearWideOrphanAt(x, y int) {
	rowStart := y * b.width
	existing := b.cells[rowStart+x]
	if existing.Width == 2 && x+1 < b.width {
		b.cells[rowStart+x+1] = cell.BlankCell
	} else if existing.Width == 0 && x > 0 && b.cells[rowStart+x-1].Width == 2 {
		b.cells[rowStart+x-1] = cell.BlankCell
	}
}

// prepareWriteCell cleans up any existing wide-character halves that will be overwritten
// by a cell of width w at (x, y).
func (b *Buffer) prepareWriteCell(x, y int, w uint8) {
	b.clearWideOrphanAt(x, y)
	if w == 2 && x+2 < b.width {
		rowStart := y * b.width
		if b.cells[rowStart+x+1].Width == 2 {
			b.cells[rowStart+x+2] = cell.BlankCell
		}
	}
}

// InBounds returns true if (x, y) is inside the buffer boundaries.
func (b *Buffer) InBounds(x, y int) bool {
	return x >= 0 && x < b.width && y >= 0 && y < b.height
}

// Index calculates the 1D slice index for coordinates (x, y).
// Callers should verify InBounds beforehand.
func (b *Buffer) Index(x, y int) int {
	return y*b.width + x
}

// Cell returns a pointer to the cell at (x, y), or nil if out of bounds.
func (b *Buffer) Cell(x, y int) *cell.Cell {
	if !b.InBounds(x, y) {
		return nil
	}
	return &b.cells[y*b.width+x]
}

// Set places a cell at (x, y) if within bounds.
func (b *Buffer) Set(x, y int, c cell.Cell) {
	if !b.InBounds(x, y) {
		return
	}
	if b.clipRect != nil && !b.clipRect.Contains(x, y) {
		return
	}
	idx := y*b.width + x
	if c.Width == 2 {
		if x+1 >= b.width || (b.clipRect != nil && !b.clipRect.Contains(x+1, y)) {
			b.clearWideOrphanAt(x, y)
			c.Rune = ' '
			c.Width = 1
			b.cells[idx] = c
			b.dirtyRows[y] = true
			return
		}
		b.prepareWriteCell(x, y, 2)
		b.cells[idx] = c
		b.cells[idx+1] = cell.Cell{
			Rune:     0,
			Width:    0,
			Modifier: c.Modifier,
			FgType:   c.FgType,
			BgType:   c.BgType,
			Fg:       c.Fg,
			Bg:       c.Bg,
		}
		b.dirtyRows[y] = true
		return
	}
	b.clearWideOrphanAt(x, y)
	b.cells[idx] = c
	b.dirtyRows[y] = true
}

// SetRune places a rune at (x, y) with the specified colors and modifiers.
func (b *Buffer) SetRune(x, y int, r rune, fg, bg cell.Color, mod cell.Modifier) {
	if !b.InBounds(x, y) {
		return
	}
	if b.clipRect != nil && !b.clipRect.Contains(x, y) {
		return
	}
	if r < 32 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		r = ' '
	}
	w := uint8(RuneWidth(r))
	if w == 0 && r != 0 {
		w = 1
	}
	if w == 2 && (x+1 >= b.width || (b.clipRect != nil && !b.clipRect.Contains(x+1, y))) {
		r = ' '
		w = 1
	}

	b.prepareWriteCell(x, y, w)

	idx := y*b.width + x
	b.cells[idx] = cell.Cell{
		Rune:     r,
		Width:    w,
		Modifier: mod,
		FgType:   fg.Type,
		BgType:   bg.Type,
		Fg:       fg.Value,
		Bg:       bg.Value,
	}

	// If wide character, mark continuation cell to the right
	if w == 2 {
		b.cells[idx+1] = cell.Cell{
			Rune:     0,
			Width:    0,
			Modifier: mod,
			FgType:   fg.Type,
			BgType:   bg.Type,
			Fg:       fg.Value,
			Bg:       bg.Value,
		}
	}
	b.dirtyRows[y] = true
}

// SetCluster places a grapheme cluster at (x, y) with the specified colors and modifiers.
// Single-rune strings are stored directly via SetRune without touching the cluster table.
func (b *Buffer) SetCluster(x, y int, cluster string, fg, bg cell.Color, mod cell.Modifier) {
	if len(cluster) == 0 || !b.InBounds(x, y) {
		return
	}
	if b.clipRect != nil && !b.clipRect.Contains(x, y) {
		return
	}

	r0, sz0 := utf8.DecodeRuneInString(cluster)
	if sz0 == len(cluster) {
		b.SetRune(x, y, r0, fg, bg, mod)
		return
	}

	_, cw, _ := nextGrapheme(cluster, 0)
	if cw == 0 {
		return
	}
	w := uint8(cw)
	if w > 2 {
		w = 2
	}

	if w == 2 && (x+1 >= b.width || (b.clipRect != nil && !b.clipRect.Contains(x+1, y))) {
		b.clearWideOrphanAt(x, y)
		b.cells[y*b.width+x] = cell.Cell{
			Rune:     ' ',
			Width:    1,
			Modifier: mod,
			FgType:   fg.Type,
			BgType:   bg.Type,
			Fg:       fg.Value,
			Bg:       bg.Value,
		}
		b.dirtyRows[y] = true
		return
	}

	id := b.internCluster(cluster)
	b.prepareWriteCell(x, y, w)

	idx := y*b.width + x
	b.cells[idx] = cell.Cell{
		Rune:     cell.ClusterFlag | rune(id),
		Width:    w,
		Modifier: mod,
		FgType:   fg.Type,
		BgType:   bg.Type,
		Fg:       fg.Value,
		Bg:       bg.Value,
	}

	if w == 2 {
		b.cells[idx+1] = cell.Cell{
			Rune:     0,
			Width:    0,
			Modifier: mod,
			FgType:   fg.Type,
			BgType:   bg.Type,
			Fg:       fg.Value,
			Bg:       bg.Value,
		}
	}
	b.dirtyRows[y] = true
}

// SetString draws a UTF-8 string horizontally starting at (x, y), clipped to buffer width.
// Multi-rune grapheme clusters (ZWJ sequences, combining marks, skin-tone modifiers) are
// stored via the buffer's cluster table. Returns the X coordinate where the next character would be drawn.
func (b *Buffer) SetString(x, y int, s string, fg, bg cell.Color, mod cell.Modifier) int {
	if y < 0 || y >= b.height {
		return x
	}

	currX := x
	rowStart := y * b.width
	i := 0
	for i < len(s) {
		if currX >= b.width {
			break
		}

		// ASCII fast-path when not followed by a multi-byte UTF-8 sequence (e.g. combining mark)
		b0 := s[i]
		if b0 < 0x80 && (i+1 >= len(s) || s[i+1] < 0x80) {
			if b0 < 0x20 || b0 == 0x7F {
				i++
				continue
			}
			if currX < 0 || (b.clipRect != nil && !b.clipRect.Contains(currX, y)) {
				currX++
				i++
				continue
			}
			idx := rowStart + currX
			if b.cells[idx].Width != 1 {
				b.clearWideOrphanAt(currX, y)
			}
			b.cells[idx] = cell.Cell{
				Rune:     rune(b0),
				Width:    1,
				Modifier: mod,
				FgType:   fg.Type,
				BgType:   bg.Type,
				Fg:       fg.Value,
				Bg:       bg.Value,
			}
			b.dirtyRows[y] = true
			currX++
			i++
			continue
		}

		next, w, isMulti := nextGrapheme(s, i)
		if w == 0 {
			i = next
			continue
		}

		if currX < 0 {
			if w == 2 && currX == -1 && (b.clipRect == nil || b.clipRect.Contains(0, y)) && b.width > 0 {
				b.clearWideOrphanAt(0, y)
				b.cells[rowStart] = cell.Cell{
					Rune:     ' ',
					Width:    1,
					Modifier: mod,
					FgType:   fg.Type,
					BgType:   bg.Type,
					Fg:       fg.Value,
					Bg:       bg.Value,
				}
				b.dirtyRows[y] = true
			}
			currX += w
			i = next
			continue
		}

		if b.clipRect != nil && !b.clipRect.Contains(currX, y) {
			if w == 2 && currX+1 < b.width && b.clipRect.Contains(currX+1, y) {
				b.clearWideOrphanAt(currX+1, y)
				b.cells[rowStart+currX+1] = cell.Cell{
					Rune:     ' ',
					Width:    1,
					Modifier: mod,
					FgType:   fg.Type,
					BgType:   bg.Type,
					Fg:       fg.Value,
					Bg:       bg.Value,
				}
				b.dirtyRows[y] = true
			}
			currX += w
			i = next
			continue
		}

		if w == 2 && (currX+1 >= b.width || (b.clipRect != nil && !b.clipRect.Contains(currX+1, y))) {
			b.clearWideOrphanAt(currX, y)
			b.cells[rowStart+currX] = cell.Cell{
				Rune:     ' ',
				Width:    1,
				Modifier: mod,
				FgType:   fg.Type,
				BgType:   bg.Type,
				Fg:       fg.Value,
				Bg:       bg.Value,
			}
			b.dirtyRows[y] = true
			currX++
			if currX >= b.width {
				break
			}
			i = next
			continue
		}

		var cellRune rune
		if isMulti {
			cellRune = cell.ClusterFlag | rune(b.internCluster(s[i:next]))
		} else {
			cellRune, _ = utf8.DecodeRuneInString(s[i:next])
		}

		b.prepareWriteCell(currX, y, uint8(w))
		idx := rowStart + currX
		b.cells[idx] = cell.Cell{
			Rune:     cellRune,
			Width:    uint8(w),
			Modifier: mod,
			FgType:   fg.Type,
			BgType:   bg.Type,
			Fg:       fg.Value,
			Bg:       bg.Value,
		}

		if w == 2 {
			b.cells[idx+1] = cell.Cell{
				Rune:     0,
				Width:    0,
				Modifier: mod,
				FgType:   fg.Type,
				BgType:   bg.Type,
				Fg:       fg.Value,
				Bg:       bg.Value,
			}
			currX += 2
		} else {
			currX++
		}
		b.dirtyRows[y] = true
		i = next
	}
	return currX
}

// Fill fills the given rectangular area with the specified cell.
func (b *Buffer) Fill(rect Rect, c cell.Cell) {
	intersect := b.area.Intersection(rect)
	if b.clipRect != nil {
		intersect = intersect.Intersection(*b.clipRect)
	}
	if intersect.IsEmpty() {
		return
	}

	if c.Width == 2 {
		cont := cell.Cell{
			Rune:     0,
			Width:    0,
			Modifier: c.Modifier,
			FgType:   c.FgType,
			BgType:   c.BgType,
			Fg:       c.Fg,
			Bg:       c.Bg,
		}
		pad := cell.Cell{
			Rune:     ' ',
			Width:    1,
			Modifier: c.Modifier,
			FgType:   c.FgType,
			BgType:   c.BgType,
			Fg:       c.Fg,
			Bg:       c.Bg,
		}
		for y := intersect.Y; y < intersect.Bottom(); y++ {
			rowStart := y * b.width
			lx := intersect.X
			if lx > 0 && b.cells[rowStart+lx].Width == 0 && b.cells[rowStart+lx-1].Width == 2 {
				b.cells[rowStart+lx-1] = cell.BlankCell
			}
			rx := intersect.Right() - 1
			if rx+1 < b.width && b.cells[rowStart+rx].Width == 2 {
				b.cells[rowStart+rx+1] = cell.BlankCell
			}
			for x := intersect.X; x < intersect.Right(); {
				if x+1 >= intersect.Right() {
					b.cells[rowStart+x] = pad
					break
				}
				b.cells[rowStart+x] = c
				b.cells[rowStart+x+1] = cont
				x += 2
			}
			b.dirtyRows[y] = true
		}
		return
	}

	for y := intersect.Y; y < intersect.Bottom(); y++ {
		rowStart := y * b.width
		lx := intersect.X
		if lx > 0 && b.cells[rowStart+lx].Width == 0 && b.cells[rowStart+lx-1].Width == 2 {
			b.cells[rowStart+lx-1] = cell.BlankCell
		}
		rx := intersect.Right() - 1
		if rx+1 < b.width && b.cells[rowStart+rx].Width == 2 {
			b.cells[rowStart+rx+1] = cell.BlankCell
		}
		for x := intersect.X; x < intersect.Right(); x++ {
			b.cells[rowStart+x] = c
		}
		b.dirtyRows[y] = true
	}
}

// Clear clears the given rectangle back to BlankCell.
func (b *Buffer) Clear(rect Rect) {
	b.Fill(rect, cell.BlankCell)
	if b.clipRect == nil && b.area.Intersection(rect) == b.area {
		if len(b.clusters) > 0 {
			b.clusters = b.clusters[:0]
		}
		if len(b.graphics) > 0 {
			clear(b.graphics)
			b.graphics = b.graphics[:0]
		}
	}
}

// CopyFrom copies all cells from another buffer with identical dimensions.
func (b *Buffer) CopyFrom(src *Buffer) {
	if b.width != src.width || b.height != src.height {
		b.Resize(src.width, src.height)
	}
	copy(b.cells, src.cells)
	b.CopyClustersFrom(src)
	if len(src.graphics) > 0 {
		b.graphics = append(b.graphics[:0], src.graphics...)
	} else if len(b.graphics) > 0 {
		clear(b.graphics)
		b.graphics = b.graphics[:0]
	}
	for y := range b.dirtyRows {
		b.dirtyRows[y] = true
	}
}

// AddOverlay enqueues an overlay drawing function to be executed during the overlay pass.
func (b *Buffer) AddOverlay(fn OverlayFunc) {
	if fn != nil {
		b.overlays = append(b.overlays, fn)
	}
}

// RenderOverlays executes all queued overlay drawing functions in order, on top of normal cells,
// bypassing any active clipping rectangle so popups and dropdowns render over container borders.
func (b *Buffer) RenderOverlays() {
	if len(b.overlays) == 0 {
		return
	}
	origClip := b.clipRect
	b.clipRect = nil
	defer func() {
		b.clipRect = origClip
	}()

	for len(b.overlays) > 0 {
		current := b.overlays
		b.overlays = nil
		for _, fn := range current {
			if fn != nil {
				fn(b)
			}
		}
	}
}

// HasOverlays returns true if there are pending overlay drawing functions.
func (b *Buffer) HasOverlays() bool {
	return len(b.overlays) > 0
}

