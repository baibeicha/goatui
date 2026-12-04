# Пакет `media`

Путь импорта: `github.com/baibeicha/goatui/pkg/media`

Пакет `media` обеспечивает отображение изображений и анимированных GIF в терминале через несколько протоколов (`ProtoKitty`, `ProtoITerm2`, `ProtoSixel`, `ProtoHalfBlock`, `ProtoBraille`) с автоматическим определением возможностей терминала.

## Функции

- `ConvertToRGBA(src image.Image) *image.RGBA`: Преобразует изображение в формат `*image.RGBA`.
- `RenderHalfBlock(buf *buffer.Buffer, area buffer.Rect, img image.Image, mode ScaleMode)`: Отрисовывает изображение с помощью `HalfBlockRenderer` по умолчанию.
- `SetProtocol(p Protocol)`: Явно переопределяет активный графический протокол.

## Типы

### Protocol

`type Protocol int` — определяет протокол вывода графики в терминал:
- `ProtoKitty Protocol = iota`: Kitty Graphics Protocol.
- `ProtoITerm2`: iTerm2 Inline Images Protocol.
- `ProtoSixel`: Растровая графика DEC Sixel.
- `ProtoHalfBlock`: TrueColor 24-битный рендеринг полублоками (`▀`, 2 пикселя на ячейку).
- `ProtoBraille`: Запасной режим на основе символов Брайля (матрица 2x4).

Функции и методы:
- `DetectProtocol() Protocol`: Выполняет однократное определение лучшего поддерживаемого протокола в порядке `Kitty -> iTerm2 -> Sixel -> Half-Block TrueColor -> Braille` и кэширует результат.
- `CurrentProtocol() Protocol`: Возвращает текущий активный протокол без запуска определения.
- `(p Protocol) String() string`

### ScaleMode

`type ScaleMode int` — определяет способ масштабирования изображения:
- `ScaleFit ScaleMode = iota`: С сохранением пропорций.
- `ScaleFill`: Заполнение всей области с обрезкой лишнего.
- `ScaleStretch`: Растяжение точно под целевую ширину и высоту.

### BrailleRenderer

Отрисовывает изображения с помощью символов Брайля (`U+2800-U+28FF`, матрица 2x4 на ячейку).

Поля:
- `Threshold uint8`: Порог яркости для включения точки (по умолчанию: `128`).
- `Dithering bool`

Конструктор и метод:
- `NewBrailleRenderer() *BrailleRenderer`
- `(br *BrailleRenderer) DrawImage(buf *buffer.Buffer, area buffer.Rect, img image.Image)`

### HalfBlockRenderer

Отрисовывает изображения с помощью 24-битных TrueColor полублоков (`▀`).

Поля:
- `FontAspectRatio float64`

Конструктор и метод:
- `NewHalfBlockRenderer() *HalfBlockRenderer`
- `(r *HalfBlockRenderer) DrawImage(buf *buffer.Buffer, area buffer.Rect, img image.Image, mode ScaleMode)`

### Кодировщики (`KittyEncoder`, `ITerm2Encoder`, `SixelEncoder`)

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
  - `(e *SixelEncoder) Encode(img image.Image) []byte`: Квантует цвета в 64-цветную палитру (`4x4x4`) со сжатием RLE.

### ImageWidget

Отображает изображения в границах терминала с использованием наилучшего доступного протокола. Содержит неэкспортируемые поля.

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

Отображает и воспроизводит последовательности кадров и анимированные GIF. Содержит неэкспортируемые поля.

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
