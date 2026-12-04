# Package `animation`

Import path: `github.com/baibeicha/goatui/pkg/animation`

Package `animation` provides easing curves, linear interpolation helpers, thread-safe animation controllers, sequential/parallel orchestration, spring physics, smooth scalar tracking, transitions, and particle systems.

## Functions

### Easing Curves

All easing functions take `t float64` in `[0.0, 1.0]` and return `float64`:
- `Linear(t float64) float64`
- `EaseInQuad`, `EaseOutQuad`, `EaseInOutQuad`
- `EaseInCubic`, `EaseOutCubic`, `EaseInOutCubic`
- `EaseInQuart`, `EaseOutQuart`, `EaseInOutQuart`
- `EaseInSine`, `EaseOutSine`, `EaseInOutSine`
- `EaseInExpo`, `EaseOutExpo`, `EaseInOutExpo`
- `EaseInBack`, `EaseOutBack`, `EaseInOutBack`
- `EaseInElastic`, `EaseOutElastic`, `EaseInOutElastic`
- `EaseInBounce`, `EaseOutBounce`, `EaseInOutBounce`

### Interpolation & Transitions

- `LerpFloat(a, b, t float64) float64`: Linear interpolation between `a` and `b`.
- `LerpInt(a, b int, t float64) int`: Rounded linear interpolation between integers `a` and `b`.
- `LerpPoint(x1, y1, x2, y2 int, t float64) (int, int)`: Interpolated screen coordinates.
- `LerpRect(r1, r2 buffer.Rect, t float64) buffer.Rect`: Linearly interpolates position and size.
- `LerpColor(c1, c2 cell.Color, t float64) cell.Color`: Smoothly interpolates between two colors in 24-bit RGB space.
- `FadeColor(from, to cell.Color, progress float64) cell.Color`: Interpolates between `from` (0.0) and `to` (1.0).
- `PulseColor(base, peak cell.Color, phase float64) cell.Color`: Oscillates between `base` and `peak` based on `phase`.
- `ShimmerOffset(width int, progress float64) int`: Returns horizontal index (`0..width-1`) of a sweeping shimmer highlight.
- `SlideRect(target buffer.Rect, offset int, dir SlideDirection, progress float64) buffer.Rect`: Calculates displaced rectangle for a slide transition.

## Types

### EasingFunc

`type EasingFunc func(t float64) float64`

### AnimationMode

`type AnimationMode int` — loop mode:
- `LoopOnce AnimationMode = iota`
- `LoopRepeat`
- `LoopPingPong`

### AnimationStatus

`type AnimationStatus int` — lifecycle state:
- `StatusStopped AnimationStatus = iota`
- `StatusRunning`
- `StatusPaused`
- `StatusCompleted`

### SlideDirection

`type SlideDirection int` — direction an element slides from:
- `SlideFromLeft SlideDirection = iota`
- `SlideFromRight`
- `SlideFromTop`
- `SlideFromBottom`

### AnimationController

Manages time progression, easing, and state for animations (thread-safe). Has unexported fields.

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

### SequenceController & ParallelController

- `SequenceController`: Orchestrates controllers sequentially.
  - `NewSequence(controllers ...*AnimationController) *SequenceController`
  - `(s *SequenceController) Advance(dt time.Duration)`
  - `(s *SequenceController) IsCompleted() bool`
  - `(s *SequenceController) Progress() float64`
- `ParallelController`: Orchestrates controllers concurrently.
  - `NewParallel(controllers ...*AnimationController) *ParallelController`
  - `(p *ParallelController) Advance(dt time.Duration)`
  - `(p *ParallelController) IsCompleted() bool`
  - `(p *ParallelController) Progress() float64`

### SmoothFloat

Provides exponential smooth following of a scalar value. Has unexported fields.

- `NewSmoothFloat(initial float64, speed float64) *SmoothFloat`
- `(s *SmoothFloat) SetTarget(target float64)`
- `(s *SmoothFloat) Snap(val float64)`
- `(s *SmoothFloat) Update(dt float64) float64`
- `(s *SmoothFloat) Value() float64`
- `(s *SmoothFloat) Target() float64`
- `(s *SmoothFloat) IsSettled() bool`

### SpringConfig & SpringSimulation

- `SpringConfig`: `Stiffness float64`, `Damping float64`, `Mass float64`, `Precision float64`.
  - `DefaultSpring() SpringConfig`
  - `BouncySpring() SpringConfig`
  - `GentleSpring() SpringConfig`
- `SpringSimulation`: `Config SpringConfig`, `Current float64`, `Target float64`, `Velocity float64`, `Settled bool`.
  - `NewSpringSimulation(initial, target float64, config SpringConfig) *SpringSimulation`
  - `(s *SpringSimulation) SetTarget(target float64)`
  - `(s *SpringSimulation) Update(dt float64) (float64, bool)`

### Particle & ParticleSystem

- `Particle`: `X, Y float64`, `Vx, Vy float64`, `Life, MaxLife float64`, `Rune rune`, `Color cell.Color`.
- `ParticleSystem`: Manages a collection of particles. Has unexported fields.
  - `NewParticleSystem(bounds buffer.Rect, gravity float64) *ParticleSystem`
  - `(ps *ParticleSystem) Emit(count int, x, y float64, vxMin, vxMax, vyMin, vyMax, lifeMin, lifeMax float64, runes []rune, colors []cell.Color)`
  - `(ps *ParticleSystem) EmitConfetti(count int, x, y float64)`
  - `(ps *ParticleSystem) EmitSparks(count int, x, y float64)`
  - `(ps *ParticleSystem) SetBounds(bounds buffer.Rect)`
  - `(ps *ParticleSystem) Update(dt float64)`
  - `(ps *ParticleSystem) Draw(buf *buffer.Buffer, area buffer.Rect)`
