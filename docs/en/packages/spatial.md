# Package `spatial`

Import path: `github.com/baibeicha/goatui/pkg/spatial`

Package `spatial` tracks interactive rectangular regions on screen and resolves mouse hit-testing by Z-index.

## Types

### HitTarget

Represents an interactive screen region registered during frame rendering.

Fields:
- `ID string`
- `Area buffer.Rect`
- `ZIndex int`
- `UserData any`

### SpatialMap

Tracks interactive rectangular areas on screen and routes mouse interactions. Has unexported fields.

Constructor:
- `NewSpatialMap() *SpatialMap`: Creates a new empty spatial map.

Methods:
- `(sm *SpatialMap) Register(id string, area buffer.Rect, zIndex int, userData any)`: Registers an interactive rectangular target with `id` and `zIndex`.
- `(sm *SpatialMap) HitTest(x, y int) (HitTarget, bool)`: Finds the topmost target (highest Z-index) containing `(x, y)`.
- `(sm *SpatialMap) HitTestAll(x, y int) []HitTarget`: Returns all registered targets containing `(x, y)`, ordered from highest Z-index to lowest.
- `(sm *SpatialMap) Reset()`: Clears all registered targets while retaining underlying slice capacity.
- `(sm *SpatialMap) Targets() []HitTarget`: Returns a snapshot copy of all registered targets.
