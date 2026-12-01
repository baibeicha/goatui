package media

import (
	"image"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

type brailleRGB struct {
	r, g, b uint8
}

// BrailleRenderer renders images using Unicode Braille patterns (U+2800-U+28FF).
// Each cell maps to a 2x4 dot matrix, providing 8 subpixels per terminal cell.
type BrailleRenderer struct {
	Threshold uint8 // Luminance threshold for dot on/off (default: 128)
	Dithering bool

	dotBuf []bool
	colBuf []brailleRGB
	errBuf []float64
}

// NewBrailleRenderer creates a new BrailleRenderer with default settings.
func NewBrailleRenderer() *BrailleRenderer {
	return &BrailleRenderer{Threshold: 128}
}

// brailleOffset maps (dx, dy) within a 2x4 cell to the braille bit offset.
// Braille Unicode dots are arranged:
//
//	(0,0)=bit0  (1,0)=bit3
//	(0,1)=bit1  (1,1)=bit4
//	(0,2)=bit2  (1,2)=bit5
//	(0,3)=bit6  (1,3)=bit7
var brailleOffset = [2][4]uint8{
	{0, 1, 2, 6}, // column 0
	{3, 4, 5, 7}, // column 1
}

// DrawImage renders an image into the given buffer area using braille characters.
// Each cell represents a 2x4 pixel block from the source image.
// Uses the dominant color of the block as the foreground color.
func (br *BrailleRenderer) DrawImage(buf *buffer.Buffer, area buffer.Rect, img image.Image) {
	if buf == nil || area.IsEmpty() || img == nil {
		return
	}

	pr := newPixelReader(img)
	bounds := pr.bounds
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return
	}

	// Canvas dimensions in braille subpixels
	canvasW := area.Width * 2  // 2 dots per cell horizontally
	canvasH := area.Height * 4 // 4 dots per cell vertically

	scaleX := float64(srcW) / float64(canvasW)
	scaleY := float64(srcH) / float64(canvasH)

	totalDots := canvasW * canvasH
	if cap(br.dotBuf) < totalDots {
		br.dotBuf = make([]bool, totalDots)
	} else {
		br.dotBuf = br.dotBuf[:totalDots]
	}

	if cap(br.colBuf) < totalDots {
		br.colBuf = make([]brailleRGB, totalDots)
	} else {
		br.colBuf = br.colBuf[:totalDots]
	}

	errW := canvasW + 2
	if br.Dithering {
		errLen := errW * (canvasH + 2)
		if cap(br.errBuf) < errLen {
			br.errBuf = make([]float64, errLen)
		} else {
			br.errBuf = br.errBuf[:errLen]
			clear(br.errBuf)
		}
	}

	thresh := float64(br.Threshold)
	for y := 0; y < canvasH; y++ {
		rowOff := y * canvasW
		srcY := int(float64(y)*scaleY + 0.5)
		if srcY >= srcH {
			srcY = srcH - 1
		} else if srcY < 0 {
			srcY = 0
		}
		absY := bounds.Min.Y + srcY

		errRow1 := (y + 1) * errW
		errRow2 := (y + 2) * errW

		for x := 0; x < canvasW; x++ {
			srcX := int(float64(x)*scaleX + 0.5)
			if srcX >= srcW {
				srcX = srcW - 1
			} else if srcX < 0 {
				srcX = 0
			}

			r8, g8, b8 := pr.rgbAt(bounds.Min.X+srcX, absY)
			idx := rowOff + x
			br.colBuf[idx] = brailleRGB{r8, g8, b8}

			lum := 0.299*float64(r8) + 0.587*float64(g8) + 0.114*float64(b8)

			if br.Dithering {
				lum += br.errBuf[errRow1+x+1]
				if lum < 0 {
					lum = 0
				} else if lum > 255 {
					lum = 255
				}
			}

			isOn := lum >= thresh
			br.dotBuf[idx] = isOn

			if br.Dithering {
				var err float64
				if isOn {
					err = lum - 255
				} else {
					err = lum
				}

				br.errBuf[errRow1+x+2] += err * 7 / 16
				br.errBuf[errRow2+x] += err * 3 / 16
				br.errBuf[errRow2+x+1] += err * 5 / 16
				br.errBuf[errRow2+x+2] += err * 1 / 16
			}
		}
	}

	for cy := 0; cy < area.Height; cy++ {
		baseY := cy * 4
		for cx := 0; cx < area.Width; cx++ {
			baseX := cx * 2
			var pattern uint8
			var rSum, gSum, bSum uint32
			var dotCount uint32

			for dy := 0; dy < 4; dy++ {
				rowOff := (baseY + dy) * canvasW
				for dx := 0; dx < 2; dx++ {
					subIdx := rowOff + baseX + dx
					if br.dotBuf[subIdx] {
						pattern |= 1 << brailleOffset[dx][dy]
						c := br.colBuf[subIdx]
						rSum += uint32(c.r)
						gSum += uint32(c.g)
						bSum += uint32(c.b)
						dotCount++
					}
				}
			}

			brailleRune := rune(0x2800 + int(pattern))

			var fg cell.Color
			if dotCount > 0 {
				fg = cell.RGB(
					uint8(rSum/dotCount),
					uint8(gSum/dotCount),
					uint8(bSum/dotCount),
				)
			} else {
				fg = cell.DefaultColor()
			}

			buf.SetRune(
				area.X+cx,
				area.Y+cy,
				brailleRune,
				fg,
				cell.DefaultColor(),
				cell.AttrNone,
			)
		}
	}
}
