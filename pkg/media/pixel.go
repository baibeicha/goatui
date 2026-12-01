package media

import (
	"image"
)

// pixelReader provides fast direct pixel access for common image formats
// (*image.RGBA, *image.NRGBA, *image.RGBA64) without per-pixel interface dispatch.
type pixelReader struct {
	img    image.Image
	rgba   *image.RGBA
	nrgba  *image.NRGBA
	rgba64 *image.RGBA64
	bounds image.Rectangle
}

func newPixelReader(img image.Image) pixelReader {
	pr := pixelReader{
		img:    img,
		bounds: img.Bounds(),
	}
	switch v := img.(type) {
	case *image.RGBA:
		pr.rgba = v
	case *image.NRGBA:
		pr.nrgba = v
	case *image.RGBA64:
		pr.rgba64 = v
	default:
		pr.rgba = ConvertToRGBA(img)
		if pr.rgba != nil {
			pr.bounds = pr.rgba.Bounds()
		}
	}
	return pr
}

func (pr *pixelReader) rgbAt(x, y int) (uint8, uint8, uint8) {
	if pr.rgba != nil {
		off := pr.rgba.PixOffset(x, y)
		p := pr.rgba.Pix[off : off+3 : off+3]
		return p[0], p[1], p[2]
	}
	if pr.nrgba != nil {
		off := pr.nrgba.PixOffset(x, y)
		p := pr.nrgba.Pix[off : off+4 : off+4]
		a := p[3]
		if a == 255 {
			return p[0], p[1], p[2]
		}
		if a == 0 {
			return 0, 0, 0
		}
		r := (uint32(p[0]) * 0x101 * uint32(a) / 0xff) >> 8
		g := (uint32(p[1]) * 0x101 * uint32(a) / 0xff) >> 8
		b := (uint32(p[2]) * 0x101 * uint32(a) / 0xff) >> 8
		return uint8(r), uint8(g), uint8(b)
	}
	if pr.rgba64 != nil {
		off := pr.rgba64.PixOffset(x, y)
		p := pr.rgba64.Pix[off : off+6 : off+6]
		return p[0], p[2], p[4]
	}
	r, g, b, _ := pr.img.At(x, y).RGBA()
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
}
