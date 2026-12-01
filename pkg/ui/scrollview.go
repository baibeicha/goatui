package ui

import (
	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

var _ View = (*ScrollView)(nil)

// ScrollView wraps a View with vertical scrolling, viewport clipping, and an optional scrollbar.
type ScrollView struct {
	content       View
	contentHeight int
	viewHeight    int
	offset        int
	showScrollbar bool
	trackColor    cell.Color
	thumbColor    cell.Color
}

// NewScrollView creates a new ScrollView wrapping content with the vertical scrollbar enabled.
func NewScrollView(content View) *ScrollView {
	return &ScrollView{
		content:       content,
		showScrollbar: true,
		trackColor:    cell.ColorHex("#444455"),
		thumbColor:    cell.ColorHex("#00D2FF"),
	}
}

// SetContent replaces the scrolled child View.
func (sv *ScrollView) SetContent(content View) *ScrollView {
	sv.content = content
	return sv
}

// Content returns the wrapped child View.
func (sv *ScrollView) Content() View {
	return sv.content
}

// SetContentHeight configures the virtual height (in rows) of the wrapped content.
func (sv *ScrollView) SetContentHeight(h int) *ScrollView {
	if h < 0 {
		h = 0
	}
	sv.contentHeight = h
	sv.clampOffset()
	return sv
}

// ContentHeight returns the configured virtual content height in rows.
func (sv *ScrollView) ContentHeight() int {
	return sv.contentHeight
}

// SetOffset sets the vertical scroll offset (in rows), clamped to valid bounds.
func (sv *ScrollView) SetOffset(offset int) *ScrollView {
	sv.offset = offset
	sv.clampOffset()
	return sv
}

// Offset returns the current vertical scroll offset in rows.
func (sv *ScrollView) Offset() int {
	return sv.offset
}

// ScrollBy adjusts the vertical scroll offset by delta rows (positive scrolls down, negative scrolls up).
func (sv *ScrollView) ScrollBy(delta int) *ScrollView {
	return sv.SetOffset(sv.offset + delta)
}

// ScrollUp scrolls upward by the specified number of rows.
func (sv *ScrollView) ScrollUp(lines int) *ScrollView {
	if lines < 0 {
		lines = 0
	}
	return sv.ScrollBy(-lines)
}

// ScrollDown scrolls downward by the specified number of rows.
func (sv *ScrollView) ScrollDown(lines int) *ScrollView {
	if lines < 0 {
		lines = 0
	}
	return sv.ScrollBy(lines)
}

// PageUp scrolls upward by one viewport height (minimum 1 row).
func (sv *ScrollView) PageUp() *ScrollView {
	step := max(1, sv.viewHeight)
	return sv.ScrollBy(-step)
}

// PageDown scrolls downward by one viewport height (minimum 1 row).
func (sv *ScrollView) PageDown() *ScrollView {
	step := max(1, sv.viewHeight)
	return sv.ScrollBy(step)
}

// ScrollToTop resets the vertical scroll offset to 0.
func (sv *ScrollView) ScrollToTop() *ScrollView {
	sv.offset = 0
	return sv
}

// ScrollToBottom scrolls to the bottom of the virtual content.
func (sv *ScrollView) ScrollToBottom() *ScrollView {
	if sv.contentHeight > 0 && sv.viewHeight > 0 {
		sv.offset = max(0, sv.contentHeight-sv.viewHeight)
	} else if sv.contentHeight > 0 {
		sv.offset = sv.contentHeight
	}
	return sv
}

// SetShowScrollbar enables or disables the vertical scrollbar on the right edge.
func (sv *ScrollView) SetShowScrollbar(show bool) *ScrollView {
	sv.showScrollbar = show
	return sv
}

// SetScrollbarColors configures the track and thumb colors of the scrollbar.
func (sv *ScrollView) SetScrollbarColors(track, thumb cell.Color) *ScrollView {
	sv.trackColor = track
	sv.thumbColor = thumb
	return sv
}

func (sv *ScrollView) clampOffset() {
	if sv.offset < 0 {
		sv.offset = 0
	}
	if sv.contentHeight > 0 && sv.viewHeight > 0 {
		maxOff := max(0, sv.contentHeight-sv.viewHeight)
		if sv.offset > maxOff {
			sv.offset = maxOff
		}
	}
}

// Draw renders the visible slice of content clipped to area, along with a vertical scrollbar when overflowing.
func (sv *ScrollView) Draw(buf *buffer.Buffer, area buffer.Rect) {
	if buf == nil || area.IsEmpty() {
		return
	}

	sv.viewHeight = area.Height
	contentH := sv.contentHeight
	if contentH <= 0 {
		contentH = area.Height
	}

	needScrollbar := sv.showScrollbar && contentH > area.Height && area.Width >= 2
	contentW := area.Width
	if needScrollbar {
		contentW = area.Width - 1
	}

	maxOffset := max(0, contentH-area.Height)
	if sv.offset < 0 {
		sv.offset = 0
	} else if sv.offset > maxOffset {
		sv.offset = maxOffset
	}

	if sv.content != nil && contentW > 0 {
		scratch := buffer.NewBuffer(contentW, contentH)
		sv.content.Draw(scratch, buffer.NewRect(0, 0, contentW, contentH))

		for row := 0; row < area.Height; row++ {
			srcY := sv.offset + row
			if srcY < 0 || srcY >= contentH {
				continue
			}
			for col := 0; col < contentW; col++ {
				if c := scratch.Cell(col, srcY); c != nil {
					buf.Set(area.X+col, area.Y+row, *c)
				}
			}
		}
	}

	if needScrollbar {
		sbX := area.Right() - 1
		trackH := area.Height
		thumbH := max(1, (trackH*trackH)/contentH)
		if trackH > 1 && thumbH >= trackH {
			thumbH = trackH - 1
		}
		thumbTop := 0
		if maxOffset > 0 && trackH > thumbH {
			thumbTop = (sv.offset * (trackH - thumbH)) / maxOffset
		}

		for y := 0; y < trackH; y++ {
			if y >= thumbTop && y < thumbTop+thumbH {
				buf.SetRune(sbX, area.Y+y, '█', sv.thumbColor, cell.DefaultColor(), cell.AttrNone)
			} else {
				buf.SetRune(sbX, area.Y+y, '│', sv.trackColor, cell.DefaultColor(), cell.AttrDim)
			}
		}
	}
}
