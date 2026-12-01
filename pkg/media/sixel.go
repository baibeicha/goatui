package media

import (
	"bytes"
	"fmt"
	"image"
	"strconv"
)

// SixelEncoder encodes images into DEC Sixel format.
type SixelEncoder struct{}

// NewSixelEncoder creates a new SixelEncoder.
func NewSixelEncoder() *SixelEncoder {
	return &SixelEncoder{}
}

func writeSixelRLE(buf *bytes.Buffer, ch byte, count int) {
	if count <= 0 {
		return
	}
	if count >= 4 {
		buf.WriteByte('!')
		buf.WriteString(strconv.Itoa(count))
		buf.WriteByte(ch)
		return
	}
	for i := 0; i < count; i++ {
		buf.WriteByte(ch)
	}
}

// Encode converts an image into a Sixel DCS sequence.
// Quantizes colors into a 64-color (4x4x4) palette with RLE compression.
func (e *SixelEncoder) Encode(img image.Image) []byte {
	if img == nil {
		return nil
	}
	pr := newPixelReader(img)
	bounds := pr.bounds
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}

	var buf bytes.Buffer
	// DCS sequence start
	buf.WriteString("\x1bPq")

	// 64-color palette (4x4x4 RGB)
	for r := 0; r < 4; r++ {
		for g := 0; g < 4; g++ {
			for b := 0; b < 4; b++ {
				idx := r*16 + g*4 + b
				rp := r * 100 / 3
				gp := g * 100 / 3
				bp := b * 100 / 3
				fmt.Fprintf(&buf, "#%d;2;%d;%d;%d", idx, rp, gp, bp)
			}
		}
	}

	var masks [64][]byte
	var activeColors [64]bool

	for y := 0; y < h; y += 6 {
		clear(activeColors[:])
		for c := 0; c < 64; c++ {
			if masks[c] != nil {
				clear(masks[c])
			}
		}

		bandH := 6
		if y+bandH > h {
			bandH = h - y
		}

		for dy := 0; dy < bandH; dy++ {
			py := bounds.Min.Y + y + dy
			bit := byte(1 << dy)
			for x := 0; x < w; x++ {
				r8, g8, b8 := pr.rgbAt(bounds.Min.X+x, py)
				idx := int(r8>>6)*16 + int(g8>>6)*4 + int(b8>>6)
				if masks[idx] == nil {
					masks[idx] = make([]byte, w)
				}
				masks[idx][x] |= bit
				activeColors[idx] = true
			}
		}

		for c := 0; c < 64; c++ {
			if !activeColors[c] {
				continue
			}
			cMasks := masks[c]
			lastNonZero := -1
			for x := w - 1; x >= 0; x-- {
				if cMasks[x] > 0 {
					lastNonZero = x
					break
				}
			}
			if lastNonZero < 0 {
				continue
			}

			fmt.Fprintf(&buf, "#%d", c)
			curChar := byte(0x3F + cMasks[0])
			runLen := 1
			for x := 1; x <= lastNonZero; x++ {
				ch := byte(0x3F + cMasks[x])
				if ch == curChar {
					runLen++
				} else {
					writeSixelRLE(&buf, curChar, runLen)
					curChar = ch
					runLen = 1
				}
			}
			writeSixelRLE(&buf, curChar, runLen)
			buf.WriteByte('$')
		}
		if y+6 < h {
			buf.WriteByte('-')
		}
	}

	buf.WriteString("\x1b\\")
	return buf.Bytes()
}
