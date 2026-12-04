# Package `layout`

Import path: `github.com/baibeicha/goatui/pkg/layout`

Package `layout` provides a constraint-based 1D/2D rectangle splitting solver for dividing terminal areas into rows and columns.

## Functions

- `Split(area buffer.Rect, dir Direction, constraints ...Constraint) []buffer.Rect`: Divides `area` along `dir` according to `constraints`.
- `SplitHorizontal(area buffer.Rect, constraints ...Constraint) []buffer.Rect`: Divides `area` into side-by-side columns.
- `SplitVertical(area buffer.Rect, constraints ...Constraint) []buffer.Rect`: Divides `area` into top-to-bottom rows.
- `SplitInto(area buffer.Rect, dir Direction, constraints []Constraint, dst []buffer.Rect) []buffer.Rect`: Divides `area` in-place into `dst`, avoiding heap allocations when `dst` is reused.

## Types

### Direction

`type Direction uint8` — specifies the layout splitting axis.

Constants:
- `Horizontal Direction = iota`: Split into columns side-by-side.
- `Vertical`: Split into rows top-to-bottom.

### ConstraintType

`type ConstraintType uint8` — denotes the sizing rule applied to an element.

Constants:
- `TypeFixed ConstraintType = iota`
- `TypePercent`
- `TypeFlex`
- `TypeMin`
- `TypeMax`
- `TypeRatio`
- `TypeFlexMin`
- `TypeFlexBounded`

### Constraint

Represents a dimension constraint for layout subdivision.

Fields:
- `Type ConstraintType`
- `Val int`
- `Val2 int`
- `Val3 int`

Constructors:
- `Fixed(size int) Constraint`: Allocates an exact number of cells.
- `Percent(pct int) Constraint`: Allocates a percentage (`0..100`) of the total available length.
- `Ratio(num, den int) Constraint`: Allocates a fraction (`num / den`) of the available length.
- `Min(minSize int) Constraint`: Ensures the element receives at least `minSize` cells if space permits.
- `Max(maxSize int) Constraint`: Restricts the element to at most `maxSize` cells.
- `Flex(factor int) Constraint`: Allocates space proportionally according to `factor` relative to other `Flex` children.
- `FlexMin(minSize int) Constraint`: Participates in flex distribution with weight `1` while guaranteeing at least `minSize` cells when space permits.
- `FlexBounded(minSize, maxSize, flex int) Constraint`: Participates in flex distribution with weight `flex` while clamping to `[minSize, maxSize]`.
