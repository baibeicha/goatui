package media

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

func TestDetectProtocol(t *testing.T) {
	t.Cleanup(resetProtocolForTest)
	resetProtocolForTest()

	proto := DetectProtocol()
	if proto < ProtoKitty || proto > ProtoBraille {
		t.Errorf("Unexpected protocol enum: %d", proto)
	}

	SetProtocol(ProtoHalfBlock)
	if CurrentProtocol() != ProtoHalfBlock {
		t.Errorf("SetProtocol failed: expected ProtoHalfBlock, got %v", CurrentProtocol())
	}
}

func TestSetProtocolBeforeDetectProtocol(t *testing.T) {
	t.Cleanup(resetProtocolForTest)
	resetProtocolForTest()

	t.Setenv("KITTY_WINDOW_ID", "12345")
	SetProtocol(ProtoSixel)
	if got := DetectProtocol(); got != ProtoSixel {
		t.Fatalf("expected SetProtocol(ProtoSixel) before DetectProtocol() to persist, got %v", got)
	}
	if got := CurrentProtocol(); got != ProtoSixel {
		t.Fatalf("expected CurrentProtocol() == ProtoSixel, got %v", got)
	}
}

func TestRenderHalfBlock(t *testing.T) {
	// Create a 2x4 RGBA image
	// Row 0: Red, Green
	// Row 1: Blue, Yellow
	// Row 2: Cyan, Magenta
	// Row 3: White, Black
	img := image.NewRGBA(image.Rect(0, 0, 2, 4))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	img.Set(1, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	img.Set(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 0, A: 255})
	img.Set(0, 2, color.RGBA{R: 0, G: 255, B: 255, A: 255})
	img.Set(1, 2, color.RGBA{R: 255, G: 0, B: 255, A: 255})
	img.Set(0, 3, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	img.Set(1, 3, color.RGBA{R: 0, G: 0, B: 0, A: 255})

	// Render into a 2x2 terminal cell buffer (2 columns, 2 rows = 2 cols, 4 subpixels)
	buf := buffer.NewBuffer(2, 2)
	RenderHalfBlock(buf, buffer.NewRect(0, 0, 2, 2), img, ScaleStretch)

	// Check top-left cell (x=0, y=0)
	// Subpixel top should be Red, bottom should be Blue
	c00 := buf.Cell(0, 0)
	if c00 == nil || c00.Rune != '▀' {
		t.Fatalf("Expected rune '▀', got %+v", c00)
	}
	if c00.FgType != cell.ColorRGB || c00.BgType != cell.ColorRGB {
		t.Errorf("Expected ColorRGB for both Fg and Bg, got Fg=%d, Bg=%d", c00.FgType, c00.BgType)
	}

	rTop := uint8((c00.Fg >> 16) & 0xFF)
	bBot := uint8(c00.Bg & 0xFF)
	if rTop != 255 {
		t.Errorf("Expected top red=255, got %d", rTop)
	}
	if bBot != 255 {
		t.Errorf("Expected bottom blue=255, got %d", bBot)
	}
}

func TestImageWidget(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	w := NewImageWidget().SetImage(img).SetScaleMode(ScaleFit)

	buf := buffer.NewBuffer(20, 10)
	w.Draw(buf, buffer.NewRect(0, 0, 20, 10))

	if w.Image() == nil {
		t.Errorf("Expected non-nil image in ImageWidget")
	}
	if w.ScaleMode() != ScaleFit {
		t.Errorf("Expected ScaleFit mode")
	}
}

func TestVideoPlayerWidget(t *testing.T) {
	// Create a minimal 2-frame animated GIF in memory
	pal := []color.Color{color.Black, color.White}
	f1 := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
	f2 := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
	f2.Set(0, 0, color.White)

	g := &gif.GIF{
		Image: []*image.Paletted{f1, f2},
		Delay: []int{5, 5}, // 50ms per frame
	}

	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatalf("Failed to encode test GIF: %v", err)
	}

	player := NewVideoPlayer()
	if err := player.LoadGIFReader(&buf, "test.gif"); err != nil {
		t.Fatalf("LoadGIFReader failed: %v", err)
	}

	if player.TotalFrames() != 2 {
		t.Fatalf("Expected 2 frames, got %d", player.TotalFrames())
	}
	if player.CurrentFrame() != 0 {
		t.Errorf("Expected initial frame 0, got %d", player.CurrentFrame())
	}

	// Advance 25ms: should remain at frame 0
	changed := player.Advance(25 * time.Millisecond)
	if changed || player.CurrentFrame() != 0 {
		t.Errorf("Frame should not change before delay expires")
	}

	// Advance 30ms more (55ms total > 50ms): should advance to frame 1
	changed = player.Advance(30 * time.Millisecond)
	if !changed || player.CurrentFrame() != 1 {
		t.Errorf("Expected transition to frame 1, got frame %d, changed=%v", player.CurrentFrame(), changed)
	}

	// Advance 60ms: should loop back to frame 0
	player.Advance(60 * time.Millisecond)
	if player.CurrentFrame() != 0 {
		t.Errorf("Expected loop back to frame 0, got frame %d", player.CurrentFrame())
	}

	// Test NextFrame and PrevFrame
	player.NextFrame()
	if player.CurrentFrame() != 1 {
		t.Errorf("Expected NextFrame to advance to 1, got %d", player.CurrentFrame())
	}
	player.PrevFrame()
	if player.CurrentFrame() != 0 {
		t.Errorf("Expected PrevFrame to go back to 0, got %d", player.CurrentFrame())
	}

	// Test pause and draw
	player.Pause()
	if player.IsPlaying() {
		t.Errorf("Expected player to be paused")
	}

	tBuf := buffer.NewBuffer(10, 5)
	player.Draw(tBuf, buffer.NewRect(0, 0, 10, 5))
}

func TestBrailleRenderer(t *testing.T) {
	// Create a 2x4 image where only top-left pixel (0,0) is white
	img := image.NewRGBA(image.Rect(0, 0, 2, 4))
	img.Set(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	buf := buffer.NewBuffer(1, 1)
	br := NewBrailleRenderer()
	br.Threshold = 128
	br.DrawImage(buf, buffer.NewRect(0, 0, 1, 1), img)

	c := buf.Cell(0, 0)
	if c == nil {
		t.Fatalf("Cell (0,0) is nil")
	}
	// Dot at (0,0) is bit 0 -> 0x2800 + 1 = 0x2801 ('⠁')
	if c.Rune != '⠁' {
		t.Errorf("Expected Braille rune '⠁' (0x2801), got %q (0x%X)", c.Rune, c.Rune)
	}
}

func TestHalfBlockRendererAspectRatio(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img.Set(5, 5, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	buf := buffer.NewBuffer(10, 10)
	hbr := NewHalfBlockRenderer()
	hbr.FontAspectRatio = 0.50
	hbr.DrawImage(buf, buffer.NewRect(0, 0, 10, 10), img, ScaleFit)

	// Buffer must contain at least one half-block cell
	found := false
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if cell := buf.Cell(x, y); cell != nil && cell.Rune == '▀' {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("Expected halfblock rune '▀' to be rendered")
	}
}

func TestHalfBlockDownscaleAreaAverageAndUpscaleNearest(t *testing.T) {
	// Downscale test: 4x4 image where left half is Red (200,0,0) and right half is Blue (0,0,200),
	// top 2 rows vs bottom 2 rows. Downscaled to 1x1 cell (canvas 1x2):
	// top subpixel averages (200,0,0) + (0,0,200) -> (100,0,100).
	downImg := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				downImg.SetRGBA(x, y, color.RGBA{R: 200, G: 0, B: 0, A: 255})
			} else {
				downImg.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 200, A: 255})
			}
		}
	}

	downBuf := buffer.NewBuffer(1, 1)
	RenderHalfBlock(downBuf, buffer.NewRect(0, 0, 1, 1), downImg, ScaleStretch)
	c := downBuf.Cell(0, 0)
	if c == nil || c.Rune != '▀' {
		t.Fatalf("expected halfblock cell, got %+v", c)
	}
	rTop := uint8((c.Fg >> 16) & 0xFF)
	gTop := uint8((c.Fg >> 8) & 0xFF)
	bTop := uint8(c.Fg & 0xFF)
	if rTop != 100 || gTop != 0 || bTop != 100 {
		t.Errorf("downscale area average expected (100,0,100), got (%d,%d,%d)", rTop, gTop, bTop)
	}

	// Upscale test: crisp 2x2 image upscaled to 4x2 terminal cells (canvas 4x4) with ScaleStretch.
	// Direct/nearest sampling must preserve exact crisp colors without blending.
	upImg := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	upImg.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	upImg.SetNRGBA(1, 0, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	upImg.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 0, B: 255, A: 255})
	upImg.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	upBuf := buffer.NewBuffer(4, 2)
	RenderHalfBlock(upBuf, buffer.NewRect(0, 0, 4, 2), upImg, ScaleStretch)
	// Cell (1, 0) maps to left half (Red top, Red bottom) — must remain pure Red (255,0,0), not blended.
	c10 := upBuf.Cell(1, 0)
	if c10 == nil {
		t.Fatalf("expected non-nil cell (1,0)")
	}
	if uint8((c10.Fg>>16)&0xFF) != 255 || uint8((c10.Fg>>8)&0xFF) != 0 {
		t.Errorf("upscale nearest expected pure red (255,0,0) at (1,0), got Fg=0x%06X", c10.Fg)
	}

	// Verify RGBA64 fast path renders accurately
	img64 := image.NewRGBA64(image.Rect(0, 0, 2, 4))
	img64.SetRGBA64(0, 0, color.RGBA64{R: 0xAB00, G: 0xCD00, B: 0xEF00, A: 0xFFFF})
	buf64 := buffer.NewBuffer(2, 2)
	RenderHalfBlock(buf64, buffer.NewRect(0, 0, 2, 2), img64, ScaleStretch)
	c64 := buf64.Cell(0, 0)
	if c64 == nil || uint8((c64.Fg>>16)&0xFF) != 0xAB || uint8((c64.Fg>>8)&0xFF) != 0xCD || uint8(c64.Fg&0xFF) != 0xEF {
		t.Errorf("RGBA64 fast path mismatch, got Fg=0x%06X", c64.Fg)
	}
}

func TestBrailleRendererReuseAndNRGBA(t *testing.T) {
	br := NewBrailleRenderer()
	br.Threshold = 128
	br.Dithering = true

	img1 := image.NewNRGBA(image.Rect(0, 0, 4, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 4; x++ {
			img1.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	buf := buffer.NewBuffer(2, 2)
	br.DrawImage(buf, buffer.NewRect(0, 0, 2, 2), img1)
	if cap(br.dotBuf) < 16 || cap(br.colBuf) < 16 || cap(br.errBuf) == 0 {
		t.Fatalf("expected backing buffers to be populated")
	}

	// Reuse same renderer with a smaller area and then black image; errBuf must be cleared cleanly.
	img2 := image.NewRGBA(image.Rect(0, 0, 2, 4))
	buf2 := buffer.NewBuffer(1, 1)
	br.DrawImage(buf2, buffer.NewRect(0, 0, 1, 1), img2)
	if c := buf2.Cell(0, 0); c == nil || c.Rune != rune(0x2800) {
		t.Errorf("expected empty braille rune U+2800 for black frame, got %+v", c)
	}
}

func TestGIFDisposalCompositing(t *testing.T) {
	// Palette: 0=Transparent, 1=Red, 2=Green, 3=Blue
	pal := color.Palette{
		color.RGBA{R: 0, G: 0, B: 0, A: 0},
		color.RGBA{R: 255, G: 0, B: 0, A: 255},
		color.RGBA{R: 0, G: 255, B: 0, A: 255},
		color.RGBA{R: 0, G: 0, B: 255, A: 255},
	}

	// Logical screen 4x4:
	// Frame 0: full 4x4, Red at (0,0), DisposalNone -> persists on canvas.
	f0 := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
	f0.SetColorIndex(0, 0, 1)

	// Frame 1: sub-rect (1,1)-(2,2), Green at (1,1), DisposalBackground -> cleared after frame 1.
	f1 := image.NewPaletted(image.Rect(1, 1, 2, 2), pal)
	f1.SetColorIndex(1, 1, 2)

	// Frame 2: sub-rect (2,2)-(3,3), Blue at (2,2), DisposalPrevious -> reverts to pre-frame-2 state.
	f2 := image.NewPaletted(image.Rect(2, 2, 3, 3), pal)
	f2.SetColorIndex(2, 2, 3)

	// Frame 3: sub-rect (3,3)-(4,4), Red at (3,3), DisposalNone -> should see (0,0)=Red, (1,1)=clear, (2,2)=clear, (3,3)=Red.
	f3 := image.NewPaletted(image.Rect(3, 3, 4, 4), pal)
	f3.SetColorIndex(3, 3, 1)

	g := &gif.GIF{
		Image:    []*image.Paletted{f0, f1, f2, f3},
		Delay:    []int{5, 5, 5, 5},
		Disposal: []byte{gif.DisposalNone, gif.DisposalBackground, gif.DisposalPrevious, gif.DisposalNone},
		Config: image.Config{
			ColorModel: pal,
			Width:      4,
			Height:     4,
		},
	}

	var encoded bytes.Buffer
	if err := gif.EncodeAll(&encoded, g); err != nil {
		t.Fatalf("gif.EncodeAll failed: %v", err)
	}

	player := NewVideoPlayer()
	if err := player.LoadGIFReader(&encoded, "disposal.gif"); err != nil {
		t.Fatalf("LoadGIFReader failed: %v", err)
	}
	if player.TotalFrames() != 4 {
		t.Fatalf("expected 4 frames, got %d", player.TotalFrames())
	}

	// Frame 1 must show both (0,0)=Red (from frame 0 DisposalNone) and (1,1)=Green.
	fr1 := player.frames[1].(*image.RGBA)
	if c := fr1.RGBAAt(0, 0); c.R != 255 || c.A != 255 {
		t.Errorf("frame 1 expected (0,0) Red from DisposalNone, got %+v", c)
	}
	if c := fr1.RGBAAt(1, 1); c.G != 255 || c.A != 255 {
		t.Errorf("frame 1 expected (1,1) Green, got %+v", c)
	}

	// Frame 2 must still show (0,0)=Red, (1,1) cleared by DisposalBackground, (2,2)=Blue.
	fr2 := player.frames[2].(*image.RGBA)
	if c := fr2.RGBAAt(0, 0); c.R != 255 || c.A != 255 {
		t.Errorf("frame 2 expected (0,0) Red, got %+v", c)
	}
	if c := fr2.RGBAAt(1, 1); c.A != 0 {
		t.Errorf("frame 2 expected (1,1) cleared by DisposalBackground, got %+v", c)
	}
	if c := fr2.RGBAAt(2, 2); c.B != 255 || c.A != 255 {
		t.Errorf("frame 2 expected (2,2) Blue, got %+v", c)
	}

	// Frame 3 must show (0,0)=Red, (2,2) reverted by DisposalPrevious, and (3,3)=Red.
	fr3 := player.frames[3].(*image.RGBA)
	if c := fr3.RGBAAt(0, 0); c.R != 255 || c.A != 255 {
		t.Errorf("frame 3 expected (0,0) Red, got %+v", c)
	}
	if c := fr3.RGBAAt(2, 2); c.A != 0 {
		t.Errorf("frame 3 expected (2,2) reverted by DisposalPrevious, got %+v", c)
	}
	if c := fr3.RGBAAt(3, 3); c.R != 255 || c.A != 255 {
		t.Errorf("frame 3 expected (3,3) Red, got %+v", c)
	}
}

func TestSixelLeadingEmptyColumnsAndRLE(t *testing.T) {
	// 10x6 image: columns 0..4 black, columns 5..9 white.
	// Color 63 (white) has 5 leading empty columns (should encode "!5?") followed by 5 full-band columns ("!5~").
	img := image.NewRGBA(image.Rect(0, 0, 10, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			if x < 5 {
				img.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}

	out := string(NewSixelEncoder().Encode(img))
	if !strings.HasPrefix(out, "\x1bPq") || !strings.HasSuffix(out, "\x1b\\") {
		t.Fatalf("invalid Sixel DCS framing: %q", out)
	}
	if !strings.Contains(out, "#0!5~$") {
		t.Errorf("expected RLE '#0!5~$' for black left half, got %q", out)
	}
	if !strings.Contains(out, "#63!5?!5~$") {
		t.Errorf("expected leading empty columns RLE '#63!5?!5~$' for white right half, got %q", out)
	}
}

func TestKittyAndITerm2Encoders(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.SetRGBA(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	// Kitty APC encoding (single chunk)
	kittyOut := string(NewKittyEncoder().EncodeInRect(img, 10, 5))
	if !strings.HasPrefix(kittyOut, "\x1b_Ga=T,f=100,q=2,c=10,r=5,m=0;") || !strings.HasSuffix(kittyOut, "\x1b\\") {
		t.Fatalf("unexpected Kitty APC output: %q", kittyOut)
	}
	semi := strings.IndexByte(kittyOut, ';')
	b64 := strings.TrimSuffix(kittyOut[semi+1:], "\x1b\\")
	rawPNG, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("Kitty base64 decode failed: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(rawPNG)); err != nil {
		t.Fatalf("Kitty PNG decode failed: %v", err)
	}

	// Kitty APC chunking for noisy larger image (> 4096 base64 bytes)
	big := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			big.SetRGBA(x, y, color.RGBA{
				R: uint8((x*37 + y*17) & 0xFF),
				G: uint8((x*13 ^ y*53) & 0xFF),
				B: uint8((x*7 + y*97) & 0xFF),
				A: 255,
			})
		}
	}
	chunked := string(NewKittyEncoder().Encode(big))
	if !strings.Contains(chunked, ",m=1;") || !strings.Contains(chunked, "\x1b_Gm=0;") {
		t.Errorf("expected multi-chunk Kitty APC output with m=1 and m=0")
	}

	// iTerm2 OSC 1337 encoding
	itermOut := string(NewITerm2Encoder().EncodeInRect(img, 12, 6, false))
	if !strings.HasPrefix(itermOut, "\x1b]1337;File=inline=1;size=") || !strings.HasSuffix(itermOut, "\x07") {
		t.Fatalf("unexpected iTerm2 OSC output: %q", itermOut)
	}
	if !strings.Contains(itermOut, ";width=12;height=6;preserveAspectRatio=0:") {
		t.Errorf("expected cell size and preserveAspectRatio=0 in iTerm2 output, got %q", itermOut)
	}
}

func TestWidgetsEmitGraphicsAndFallback(t *testing.T) {
	t.Cleanup(resetProtocolForTest)
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.SetRGBA(1, 1, color.RGBA{R: 0, G: 200, B: 100, A: 255})
	area := buffer.NewRect(2, 3, 8, 4)

	for _, tc := range []struct {
		proto  Protocol
		prefix string
	}{
		{ProtoKitty, "\x1b_G"},
		{ProtoITerm2, "\x1b]1337;File="},
		{ProtoSixel, "\x1bPq"},
	} {
		SetProtocol(tc.proto)

		buf := buffer.NewBuffer(20, 10)
		iw := NewImageWidget().SetImage(img)
		iw.Draw(buf, area)
		graphics := buf.Graphics()
		if len(graphics) != 1 {
			t.Fatalf("ImageWidget (%v): expected 1 GraphicCommand, got %d", tc.proto, len(graphics))
		}
		if graphics[0].X != area.X || graphics[0].Y != area.Y || graphics[0].Width != area.Width || graphics[0].Height != area.Height {
			t.Errorf("ImageWidget (%v): wrong GraphicCommand rect %+v", tc.proto, graphics[0])
		}
		if !strings.HasPrefix(string(graphics[0].Payload), tc.prefix) {
			t.Errorf("ImageWidget (%v): expected payload prefix %q", tc.proto, tc.prefix)
		}

		pBuf := buffer.NewBuffer(20, 10)
		vp := NewVideoPlayer().SetFrames([]image.Image{img}, []time.Duration{50 * time.Millisecond})
		vp.Draw(pBuf, area)
		pGraphics := pBuf.Graphics()
		if len(pGraphics) != 1 || !strings.HasPrefix(string(pGraphics[0].Payload), tc.prefix) {
			t.Errorf("VideoPlayerWidget (%v): expected 1 GraphicCommand with prefix %q, got %d", tc.proto, tc.prefix, len(pGraphics))
		}
	}

	// Fallback: HalfBlock and Braille must NOT emit GraphicCommands and must draw cells.
	SetProtocol(ProtoHalfBlock)
	hbBuf := buffer.NewBuffer(20, 10)
	NewImageWidget().SetImage(img).Draw(hbBuf, area)
	if len(hbBuf.Graphics()) != 0 {
		t.Errorf("ProtoHalfBlock should not emit GraphicCommand")
	}
	if c := hbBuf.Cell(area.X, area.Y); c == nil || c.Rune != '▀' {
		t.Errorf("ProtoHalfBlock expected '▀' cell, got %+v", c)
	}

	brBuf := buffer.NewBuffer(20, 10)
	NewImageWidget().SetImage(img).SetProtocol(ProtoBraille).Draw(brBuf, area)
	if len(brBuf.Graphics()) != 0 {
		t.Errorf("ProtoBraille should not emit GraphicCommand")
	}
	if c := brBuf.Cell(area.X, area.Y); c == nil || c.Rune < 0x2800 || c.Rune > 0x28FF {
		t.Errorf("ProtoBraille expected braille rune, got %+v", c)
	}
}
