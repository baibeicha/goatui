# Package `media`

Import path: `github.com/baibeicha/goatui/pkg/media`

Package `media` provides terminal image and animated GIF rendering across multiple protocols (`ProtoKitty`, `ProtoITerm2`, `ProtoSixel`, `ProtoHalfBlock`, `ProtoBraille`) with automatic capability detection.

## Functions

- `ConvertToRGBA(src image.Image) *image.RGBA`: Ensures an image is in `*image.RGBA` format.
- `RenderHalfBlock(buf *buffer.Buffer, area buffer.Rect, img image.Image, mode ScaleMode)`: Renders an image using the default `HalfBlockRenderer`.
- `SetProtocol(p Protocol)`: Explicitly overrides the active graphics protocol.

## Types

### Protocol

`type Protocol int` — identifies the terminal graphics rendering protocol:
- `ProtoKitty Protocol = iota`: Kitty Graphics Protocol.
- `ProtoITerm2`: iTerm2 Inline Images Protocol.
- `ProtoSixel`: DEC Sixel raster graphics.
- `ProtoHalfBlock`: TrueColor 24-bit half-block (`▀`) rendering (2 pixels per cell).
- `ProtoBraille`: 2x4 dot matrix Braille Unicode fallback.

Functions & methods:
- `DetectProtocol() Protocol`: Performs single-pass capability detection in order `Kitty -> iTerm2 -> Sixel -> Half-Block TrueColor -> Braille` and caches the result.
- `CurrentProtocol() Protocol`: Returns the currently active protocol without triggering detection.
- `(p Protocol) String() string`

### ScaleMode

`type ScaleMode int` — dictates how an image is resized to fit terminal rectangle constraints:
- `ScaleFit ScaleMode = iota`: Maintains aspect ratio (letterboxed).
- `ScaleFill`: Fills entire bounds, cropping excess.
- `ScaleStretch`: Matches target width and height without maintaining aspect ratio.

### BrailleRenderer

Renders images using Unicode Braille patterns (`U+2800-U+28FF`, 2x4 dot matrix per cell).

Fields:
- `Threshold uint8`: Luminance threshold for dot on/off (default: `128`).
- `Dithering bool`

Constructor & method:
- `NewBrailleRenderer() *BrailleRenderer`
- `(br *BrailleRenderer) DrawImage(buf *buffer.Buffer, area buffer.Rect, img image.Image)`

### HalfBlockRenderer

Renders images into 24-bit TrueColor half-blocks (`▀`).

Fields:
- `FontAspectRatio float64`

Constructor & method:
- `NewHalfBlockRenderer() *HalfBlockRenderer`
- `(r *HalfBlockRenderer) DrawImage(buf *buffer.Buffer, area buffer.Rect, img image.Image, mode ScaleMode)`

### Encoders (`KittyEncoder`, `ITerm2Encoder`, `SixelEncoder`)

- `KittyEncoder struct{}`:
  - `NewKittyEncoder() *KittyEncoder`
  - `(e *KittyEncoder) Encode(img image.Image) []byte`
  - `(e *KittyEncoder) EncodeInRect(img image.Image, cols, rows int) []byte`
- `ITerm2Encoder struct{}`:
  - `NewITerm2Encoder() *ITerm2Encoder`
  - `(e *ITerm2Encoder) Encode(img image.Image) []byte`
  - `(e *ITerm2Encoder) EncodeInRect(img image.Image, cols, rows int, preserveAspect bool) []byte`
- `SixelEncoder struct{}`:
  - `NewSixelEncoder() *SixelEncoder`
  - `(e *SixelEncoder) Encode(img image.Image) []byte`: Quantizes colors into a 64-color (`4x4x4`) palette with RLE compression.

### ImageWidget

Displays images within terminal boundaries using the highest capability graphics protocol available. Has unexported fields.

- `NewImageWidget() *ImageWidget`
- `NewImageWidgetFromFile(path string) (*ImageWidget, error)`
- `(w *ImageWidget) LoadFile(path string) error`
- `(w *ImageWidget) SetImage(img image.Image) *ImageWidget`
- `(w *ImageWidget) Image() image.Image`
- `(w *ImageWidget) SetScaleMode(mode ScaleMode) *ImageWidget`
- `(w *ImageWidget) ScaleMode() ScaleMode`
- `(w *ImageWidget) SetProtocol(proto Protocol) *ImageWidget`
- `(w *ImageWidget) Draw(buf *buffer.Buffer, area buffer.Rect)`

### VideoPlayerWidget

Displays and animates frame sequences and animated GIFs. Has unexported fields.

- `NewVideoPlayer() *VideoPlayerWidget`
- `NewVideoPlayerFromGIF(path string) (*VideoPlayerWidget, error)`
- `(p *VideoPlayerWidget) LoadGIF(path string) error`
- `(p *VideoPlayerWidget) LoadGIFReader(r io.Reader, label string) error`
- `(p *VideoPlayerWidget) SetFrames(frames []image.Image, delays []time.Duration) *VideoPlayerWidget`
- `(p *VideoPlayerWidget) SetScaleMode(mode ScaleMode) *VideoPlayerWidget`
- `(p *VideoPlayerWidget) SetProtocol(proto Protocol) *VideoPlayerWidget`
- `(p *VideoPlayerWidget) Play()`
- `(p *VideoPlayerWidget) Pause()`
- `(p *VideoPlayerWidget) Stop()`
- `(p *VideoPlayerWidget) Toggle()`
- `(p *VideoPlayerWidget) NextFrame()`
- `(p *VideoPlayerWidget) PrevFrame()`
- `(p *VideoPlayerWidget) Advance(dt time.Duration) bool`
- `(p *VideoPlayerWidget) IsPlaying() bool`
- `(p *VideoPlayerWidget) CurrentFrame() int`
- `(p *VideoPlayerWidget) TotalFrames() int`
- `(p *VideoPlayerWidget) Draw(buf *buffer.Buffer, area buffer.Rect)`
