# Пакет `animation`

Путь импорта: `github.com/baibeicha/goatui/pkg/animation`

Пакет `animation` предоставляет кривые сглаживания (easing), функции линейной интерполяции, потокобезопасные контроллеры анимаций, последовательную и параллельную оркестрацию, пружинную физику, плавное отслеживание скаляров, переходы и системы частиц.

## Функции

### Кривые сглаживания (Easing)

Все функции принимают `t float64` в диапазоне `[0.0, 1.0]` и возвращают `float64`:
- `Linear(t float64) float64`
- `EaseInQuad`, `EaseOutQuad`, `EaseInOutQuad`
- `EaseInCubic`, `EaseOutCubic`, `EaseInOutCubic`
- `EaseInQuart`, `EaseOutQuart`, `EaseInOutQuart`
- `EaseInSine`, `EaseOutSine`, `EaseInOutSine`
- `EaseInExpo`, `EaseOutExpo`, `EaseInOutExpo`
- `EaseInBack`, `EaseOutBack`, `EaseInOutBack`
- `EaseInElastic`, `EaseOutElastic`, `EaseInOutElastic`
- `EaseInBounce`, `EaseOutBounce`, `EaseInOutBounce`

### Интерполяция и переходы

- `LerpFloat(a, b, t float64) float64`: Линейная интерполяция между `a` и `b`.
- `LerpInt(a, b int, t float64) int`: Округлённая линейная интерполяция между целыми `a` и `b`.
- `LerpPoint(x1, y1, x2, y2 int, t float64) (int, int)`: Интерполированные экранные координаты.
- `LerpRect(r1, r2 buffer.Rect, t float64) buffer.Rect`: Линейная интерполяция позиции и размера.
- `LerpColor(c1, c2 cell.Color, t float64) cell.Color`: Плавная интерполяция двух цветов в 24-битном пространстве RGB.
- `FadeColor(from, to cell.Color, progress float64) cell.Color`: Интерполяция между `from` (0.0) и `to` (1.0).
- `PulseColor(base, peak cell.Color, phase float64) cell.Color`: Осцилляция между `base` и `peak` по фазе `phase`.
- `ShimmerOffset(width int, progress float64) int`: Возвращает горизонтальный индекс (`0..width-1`) бегущего блика.
- `SlideRect(target buffer.Rect, offset int, dir SlideDirection, progress float64) buffer.Rect`: Вычисляет смещённый прямоугольник для анимации сдвига.

## Типы

### EasingFunc

`type EasingFunc func(t float64) float64`

### AnimationMode

`type AnimationMode int` — режим повторения:
- `LoopOnce AnimationMode = iota`
- `LoopRepeat`
- `LoopPingPong`

### AnimationStatus

`type AnimationStatus int` — состояние жизненного цикла:
- `StatusStopped AnimationStatus = iota`
- `StatusRunning`
- `StatusPaused`
- `StatusCompleted`

### SlideDirection

`type SlideDirection int` — направление появления элемента:
- `SlideFromLeft SlideDirection = iota`
- `SlideFromRight`
- `SlideFromTop`
- `SlideFromBottom`

### AnimationController

Управляет временем, сглаживанием и состоянием анимации (потокобезопасен). Содержит неэкспортируемые поля.

- `NewController(duration time.Duration, easing EasingFunc) *AnimationController`
- `(c *AnimationController) Play()`
- `(c *AnimationController) Pause()`
- `(c *AnimationController) Stop()`
- `(c *AnimationController) Reset()`
- `(c *AnimationController) Reverse()`
- `(c *AnimationController) Advance(dt time.Duration) float64`
- `(c *AnimationController) Value() float64`
- `(c *AnimationController) Progress() float64`
- `(c *AnimationController) Status() AnimationStatus`
- `(c *AnimationController) IsRunning() bool`
- `(c *AnimationController) IsCompleted() bool`
- `(c *AnimationController) SetDuration(d time.Duration) *AnimationController`
- `(c *AnimationController) SetDelay(d time.Duration) *AnimationController`
- `(c *AnimationController) SetEasing(fn EasingFunc) *AnimationController`
- `(c *AnimationController) SetMode(mode AnimationMode) *AnimationController`
- `(c *AnimationController) SetMaxLoops(max int) *AnimationController`
- `(c *AnimationController) SetOnUpdate(fn func(val float64)) *AnimationController`
- `(c *AnimationController) SetOnComplete(fn func()) *AnimationController`

### SequenceController и ParallelController

- `SequenceController`: Последовательное выполнение контроллеров.
  - `NewSequence(controllers ...*AnimationController) *SequenceController`
  - `(s *SequenceController) Advance(dt time.Duration)`
  - `(s *SequenceController) IsCompleted() bool`
  - `(s *SequenceController) Progress() float64`
- `ParallelController`: Параллельное выполнение контроллеров.
  - `NewParallel(controllers ...*AnimationController) *ParallelController`
  - `(p *ParallelController) Advance(dt time.Duration)`
  - `(p *ParallelController) IsCompleted() bool`
  - `(p *ParallelController) Progress() float64`

### SmoothFloat

Обеспечивает экспоненциально плавное следование за скалярным значением. Содержит неэкспортируемые поля.

- `NewSmoothFloat(initial float64, speed float64) *SmoothFloat`
- `(s *SmoothFloat) SetTarget(target float64)`
- `(s *SmoothFloat) Snap(val float64)`
- `(s *SmoothFloat) Update(dt float64) float64`
- `(s *SmoothFloat) Value() float64`
- `(s *SmoothFloat) Target() float64`
- `(s *SmoothFloat) IsSettled() bool`

### SpringConfig и SpringSimulation

- `SpringConfig`: `Stiffness float64`, `Damping float64`, `Mass float64`, `Precision float64`.
  - `DefaultSpring() SpringConfig`
  - `BouncySpring() SpringConfig`
  - `GentleSpring() SpringConfig`
- `SpringSimulation`: `Config SpringConfig`, `Current float64`, `Target float64`, `Velocity float64`, `Settled bool`.
  - `NewSpringSimulation(initial, target float64, config SpringConfig) *SpringSimulation`
  - `(s *SpringSimulation) SetTarget(target float64)`
  - `(s *SpringSimulation) Update(dt float64) (float64, bool)`

### Particle и ParticleSystem

- `Particle`: `X, Y float64`, `Vx, Vy float64`, `Life, MaxLife float64`, `Rune rune`, `Color cell.Color`.
- `ParticleSystem`: Управляет набором частиц. Содержит неэкспортируемые поля.
  - `NewParticleSystem(bounds buffer.Rect, gravity float64) *ParticleSystem`
  - `(ps *ParticleSystem) Emit(count int, x, y float64, vxMin, vxMax, vyMin, vyMax, lifeMin, lifeMax float64, runes []rune, colors []cell.Color)`
  - `(ps *ParticleSystem) EmitConfetti(count int, x, y float64)`
  - `(ps *ParticleSystem) EmitSparks(count int, x, y float64)`
  - `(ps *ParticleSystem) SetBounds(bounds buffer.Rect)`
  - `(ps *ParticleSystem) Update(dt float64)`
  - `(ps *ParticleSystem) Draw(buf *buffer.Buffer, area buffer.Rect)`
