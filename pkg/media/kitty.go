package media

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
)

const kittyChunkSize = 4096

// KittyEncoder encodes images into the Kitty Graphics Protocol (\x1b_G...).
type KittyEncoder struct{}

// NewKittyEncoder creates a new KittyEncoder.
func NewKittyEncoder() *KittyEncoder {
	return &KittyEncoder{}
}

// Encode converts an image into a Kitty Graphics APC sequence.
func (e *KittyEncoder) Encode(img image.Image) []byte {
	return e.EncodeInRect(img, 0, 0)
}

// EncodeInRect converts an image into a Kitty Graphics APC sequence sized to cols x rows terminal cells.
func (e *KittyEncoder) EncodeInRect(img image.Image, cols, rows int) []byte {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return nil
	}

	encoded := base64.StdEncoding.EncodeToString(pngBuf.Bytes())
	if len(encoded) == 0 {
		return nil
	}

	var out bytes.Buffer
	out.Grow(len(encoded) + 64)

	for off := 0; off < len(encoded); off += kittyChunkSize {
		end := off + kittyChunkSize
		more := 1
		if end >= len(encoded) {
			end = len(encoded)
			more = 0
		}

		out.WriteString("\x1b_G")
		if off == 0 {
			out.WriteString("a=T,f=100,q=2")
			if cols > 0 && rows > 0 {
				fmt.Fprintf(&out, ",c=%d,r=%d", cols, rows)
			}
			fmt.Fprintf(&out, ",m=%d", more)
		} else {
			fmt.Fprintf(&out, "m=%d", more)
		}
		out.WriteByte(';')
		out.WriteString(encoded[off:end])
		out.WriteString("\x1b\\")
	}

	return out.Bytes()
}
