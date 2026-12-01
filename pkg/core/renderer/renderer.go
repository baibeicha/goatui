package renderer

import (
	"io"
	"strconv"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

// CursorShape defines hardware terminal cursor shapes via DECSCUSR escape sequences.
type CursorShape int

const (
	CursorDefault         CursorShape = 0
	CursorBlinkBlock      CursorShape = 1
	CursorSteadyBlock     CursorShape = 2
	CursorBlinkUnderline  CursorShape = 3
	CursorSteadyUnderline CursorShape = 4
	CursorBlinkBar        CursorShape = 5
	CursorSteadyBar       CursorShape = 6
)

// Renderer orchestrates double-buffered terminal rendering with dirty-cell diffing,
// minimal ANSI escape emissions, and synchronized output (Mode 2026).
type Renderer struct {
	front                  *buffer.Buffer
	back                   *buffer.Buffer
	sgr                    sgrState
	outBuf                 []byte
	curX                   int
	curY                   int
	syncOutput             bool
	cursorVisible          bool
	cursorX                int
	cursorY                int
	cursorShape            CursorShape
	lastCursorVisible      bool
	lastCursorX            int
	lastCursorY            int
	lastCursorShape        CursorShape
	cursorStateInitialized bool
	forceFull              bool
	lastBackResetGen       uint64
}

// NewRenderer initializes a double-buffered renderer for the specified dimensions.
func NewRenderer(width, height int) *Renderer {
	initCap := width * height * 4
	if initCap < 4096 {
		initCap = 4096
	}

	r := &Renderer{
		front:      buffer.NewBuffer(width, height),
		back:       buffer.NewBuffer(width, height),
		outBuf:     make([]byte, 0, initCap),
		curX:       -1,
		curY:       -1,
		syncOutput: true, // Default to true for tear-free rendering on modern terminals
		forceFull:  true,
	}

	// Invalidate front buffer initially so first frame renders all cells completely
	for i := range r.front.Cells() {
		r.front.Cells()[i] = cell.Cell{Rune: 0xFFFF}
	}

	return r
}

// ShowCursor configures terminal hardware cursor position and DECSCUSR shape for the current frame.
func (r *Renderer) ShowCursor(x, y int, shape CursorShape) {
	r.cursorVisible = true
	r.cursorX = x
	r.cursorY = y
	r.cursorShape = shape
}

// HideCursor hides the terminal hardware cursor for the current frame.
func (r *Renderer) HideCursor() {
	r.cursorVisible = false
}

// SetSynchronized enables or disables Mode 2026 synchronized output framing.
func (r *Renderer) SetSynchronized(enabled bool) {
	r.syncOutput = enabled
}

// Resize resizes both front and back buffers to new dimensions.
func (r *Renderer) Resize(width, height int) {
	r.front.Resize(width, height)
	r.back.Resize(width, height)

	// Invalidate front buffer to force full redraw
	for i := range r.front.Cells() {
		r.front.Cells()[i] = cell.Cell{Rune: 0xFFFF}
	}

	// Force complete redraw on next render
	r.curX = -1
	r.curY = -1
	r.forceFull = true
	r.lastCursorX = -1
	r.lastCursorY = -1
}

// Back returns the writable back buffer where models and widgets draw.
func (r *Renderer) Back() *buffer.Buffer {
	return r.back
}

// Front returns the currently displayed front buffer.
func (r *Renderer) Front() *buffer.Buffer {
	return r.front
}

// Render diffs the back buffer against the front buffer, generates optimized ANSI escape
// sequences into an internal reusable buffer, and flushes them to out.
// Once written, front buffer is synchronized with back buffer.
func (r *Renderer) Render(out io.Writer) error {
	width := r.back.Width()
	height := r.back.Height()

	if width <= 0 || height <= 0 {
		return nil
	}

	// Reset scratch byte buffer length without reallocating underlying slice
	r.outBuf = r.outBuf[:0]

	// Begin Synchronized Output (Mode 2026)
	if r.syncOutput {
		r.outBuf = append(r.outBuf, "\x1b[?2026h"...)
	}

	frontCells := r.front.Cells()
	backCells := r.back.Cells()
	totalCells := width * height

	if len(frontCells) != totalCells || len(backCells) != totalCells {
		r.Resize(width, height)
		frontCells = r.front.Cells()
		backCells = r.back.Cells()
	}

	changesCount := 0
	r.curX = -1
	r.curY = -1

	checkAllRows := r.forceFull || r.back.ResetGen() != r.lastBackResetGen

	for y := 0; y < height; y++ {
		if !checkAllRows && !r.back.IsRowDirty(y) {
			continue
		}

		rowOffset := y * width
		x := 0

		for x < width {
			// Prevent terminal auto-scroll on bottom-right corner on Windows/ConPTY
			if y == height-1 && x == width-1 {
				break
			}

			idx := rowOffset + x
			bCell := backCells[idx]
			fCell := frontCells[idx]

			// If cells are identical, skip
			if !bCell.IsCluster() && !fCell.IsCluster() {
				if fCell.Equal(bCell) {
					x++
					continue
				}
			} else if bCell.IsCluster() && fCell.IsCluster() {
				if bCell.Width == fCell.Width &&
					bCell.Modifier == fCell.Modifier &&
					bCell.FgType == fCell.FgType &&
					bCell.BgType == fCell.BgType &&
					bCell.Fg == fCell.Fg &&
					bCell.Bg == fCell.Bg &&
					r.back.Cluster(bCell.ClusterID()) == r.front.Cluster(fCell.ClusterID()) {
					x++
					continue
				}
			}

			// Continuation cell of a wide character: already handled by leading cell
			if bCell.Width == 0 {
				x++
				continue
			}

			changesCount++

			// Position cursor at (x, y)
			r.outBuf = appendCursorMove(r.outBuf, r.curX, r.curY, x, y)
			r.curX = x
			r.curY = y

			// Emit necessary style and color changes
			r.outBuf = emitSGR(r.outBuf, &r.sgr, bCell)

			// Output rune or grapheme cluster
			if bCell.IsCluster() {
				clusterStr := r.back.Cluster(bCell.ClusterID())
				if clusterStr != "" {
					r.outBuf = append(r.outBuf, clusterStr...)
				} else {
					r.outBuf = append(r.outBuf, ' ')
				}
			} else {
				r.outBuf = appendRune(r.outBuf, bCell.Rune)
			}

			w := int(bCell.Width)
			if w <= 0 {
				w = 1
			}
			r.curX += w
			x += w
		}
	}

	// If there were modifications, reset SGR at end of frame to avoid style or color bleeding
	if changesCount > 0 && (r.sgr.modifier != cell.AttrNone || r.sgr.fgType != cell.ColorDefault || r.sgr.bgType != cell.ColorDefault) {
		r.outBuf = append(r.outBuf, "\x1b[0m"...)
		r.sgr.reset()
	}

	// Flush raw graphic passthrough commands (Sixel/Kitty/iTerm2) inside Mode 2026 frame
	graphics := r.back.Graphics()
	for i := range graphics {
		g := graphics[i]
		if len(g.Payload) == 0 || g.X < 0 || g.Y < 0 || g.X >= width || g.Y >= height {
			continue
		}
		r.outBuf = appendCursorMove(r.outBuf, r.curX, r.curY, g.X, g.Y)
		r.outBuf = append(r.outBuf, g.Payload...)
		r.curX = -1
		r.curY = -1
		changesCount++
	}

	// Hardware cursor positioning and shape (DECSCUSR)
	wantVisible := r.cursorVisible && r.cursorX >= 0 && r.cursorY >= 0
	cursorOutput := false

	if !r.cursorStateInitialized {
		if wantVisible {
			if r.cursorShape > 0 {
				r.outBuf = append(r.outBuf, "\x1b["...)
				r.outBuf = strconv.AppendInt(r.outBuf, int64(r.cursorShape), 10)
				r.outBuf = append(r.outBuf, " q"...)
			}
			r.outBuf = appendCursorMove(r.outBuf, r.curX, r.curY, r.cursorX, r.cursorY)
			r.curX = r.cursorX
			r.curY = r.cursorY
			r.outBuf = append(r.outBuf, "\x1b[?25h"...)
		} else {
			r.outBuf = append(r.outBuf, "\x1b[?25l"...)
		}
		cursorOutput = true
	} else if wantVisible {
		if r.cursorShape != r.lastCursorShape && (r.cursorShape > 0 || r.lastCursorShape > 0) {
			r.outBuf = append(r.outBuf, "\x1b["...)
			r.outBuf = strconv.AppendInt(r.outBuf, int64(r.cursorShape), 10)
			r.outBuf = append(r.outBuf, " q"...)
			cursorOutput = true
		}
		if !r.lastCursorVisible || r.cursorX != r.lastCursorX || r.cursorY != r.lastCursorY || (changesCount > 0 && (r.curX != r.cursorX || r.curY != r.cursorY)) {
			r.outBuf = appendCursorMove(r.outBuf, r.curX, r.curY, r.cursorX, r.cursorY)
			r.curX = r.cursorX
			r.curY = r.cursorY
			cursorOutput = true
		}
		if !r.lastCursorVisible {
			r.outBuf = append(r.outBuf, "\x1b[?25h"...)
			cursorOutput = true
		}
	} else if r.lastCursorVisible {
		r.outBuf = append(r.outBuf, "\x1b[?25l"...)
		cursorOutput = true
	}

	// End Synchronized Output (Mode 2026)
	if r.syncOutput {
		r.outBuf = append(r.outBuf, "\x1b[?2026l"...)
	}

	// Only flush to writer if there were cell/graphic changes or cursor state changes
	if (changesCount > 0 || cursorOutput) && len(r.outBuf) > 0 {
		if _, err := out.Write(r.outBuf); err != nil {
			return err
		}
	}

	// Update tracked cursor state after successful flush
	r.lastCursorVisible = wantVisible
	r.lastCursorX = r.cursorX
	r.lastCursorY = r.cursorY
	r.lastCursorShape = r.cursorShape
	r.cursorStateInitialized = true

	// Synchronize front buffer with back buffer
	copy(frontCells, backCells)
	r.front.CopyClustersFrom(r.back)
	r.back.ClearDirty()
	r.forceFull = false
	r.lastBackResetGen = r.back.ResetGen()

	return nil
}
