package media

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
)

// ITerm2Encoder encodes images into the iTerm2 Inline Images Protocol (\x1b]1337;File=...).
type ITerm2Encoder struct{}

// NewITerm2Encoder creates a new ITerm2Encoder.
func NewITerm2Encoder() *ITerm2Encoder {
	return &ITerm2Encoder{}
}

// Encode converts an image into an iTerm2 OSC 1337 inline image sequence.
func (e *ITerm2Encoder) Encode(img image.Image) []byte {
	return e.EncodeInRect(img, 0, 0, true)
}

// EncodeInRect converts an image into an iTerm2 OSC 1337 inline image sequence sized to cols x rows terminal cells.
func (e *ITerm2Encoder) EncodeInRect(img image.Image, cols, rows int, preserveAspect bool) []byte {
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

	raw := pngBuf.Bytes()
	if len(raw) == 0 {
		return nil
	}

	encoded := base64.StdEncoding.EncodeToString(raw)

	var out bytes.Buffer
	out.Grow(len(encoded) + 64)
	fmt.Fprintf(&out, "\x1b]1337;File=inline=1;size=%d", len(raw))
	if cols > 0 {
		fmt.Fprintf(&out, ";width=%d", cols)
	}
	if rows > 0 {
		fmt.Fprintf(&out, ";height=%d", rows)
	}
	if preserveAspect {
		out.WriteString(";preserveAspectRatio=1")
	} else {
		out.WriteString(";preserveAspectRatio=0")
	}
	out.WriteByte(':')
	out.WriteString(encoded)
	out.WriteByte('\x07')

	return out.Bytes()
}
