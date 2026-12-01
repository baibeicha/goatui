package layout

import "github.com/baibeicha/goatui/pkg/core/buffer"

// Split divides an area rectangle along the specified direction according to constraints.
func Split(area buffer.Rect, dir Direction, constraints ...Constraint) []buffer.Rect {
	dst := make([]buffer.Rect, len(constraints))
	return SplitInto(area, dir, constraints, dst)
}

// SplitHorizontal divides an area into side-by-side columns.
func SplitHorizontal(area buffer.Rect, constraints ...Constraint) []buffer.Rect {
	return Split(area, Horizontal, constraints...)
}

// SplitVertical divides an area into top-to-bottom rows.
func SplitVertical(area buffer.Rect, constraints ...Constraint) []buffer.Rect {
	return Split(area, Vertical, constraints...)
}

// SplitInto divides an area in-place into dst, eliminating heap allocations when dst is reused.
func SplitInto(area buffer.Rect, dir Direction, constraints []Constraint, dst []buffer.Rect) []buffer.Rect {
	n := len(constraints)
	if n == 0 {
		return dst[:0]
	}

	if cap(dst) < n {
		dst = make([]buffer.Rect, n)
	} else {
		dst = dst[:n]
	}

	totalSpace := area.Width
	if dir == Vertical {
		totalSpace = area.Height
	}

	if totalSpace <= 0 || area.IsEmpty() {
		for i := range dst {
			dst[i] = buffer.Rect{X: area.X, Y: area.Y, Width: 0, Height: 0}
		}
		return dst
	}

	// Sizes array (up to 32 elements on stack, or dynamic slice if n > 32)
	var stackSizes [32]int
	var sizes []int
	if n <= 32 {
		sizes = stackSizes[:n]
	} else {
		sizes = make([]int, n)
	}

	remaining := totalSpace

	// Pass 1: Resolve Fixed constraints first (invariant non-negotiable sizes)
	for i, c := range constraints {
		if c.Type == TypeFixed {
			size := min(c.Val, remaining)
			sizes[i] = size
			remaining -= size
		}
	}

	// Pass 2: Resolve Percent and Ratio constraints (proportional fractions of total space)
	for i, c := range constraints {
		switch c.Type {
		case TypePercent:
			size := (totalSpace * c.Val) / 100
			size = min(size, remaining)
			sizes[i] = size
			remaining -= size

		case TypeRatio:
			size := 0
			if c.Val2 > 0 {
				size = (totalSpace * c.Val) / c.Val2
			}
			size = min(size, remaining)
			sizes[i] = size
			remaining -= size
		}
	}

	// Pass 3: Resolve Min and Max constraints
	for i, c := range constraints {
		switch c.Type {
		case TypeMin, TypeMax:
			size := min(c.Val, remaining)
			sizes[i] = size
			remaining -= size
		}
	}

	// Pass 4: Distribute remaining space among Flex, FlexMin, and FlexBounded constraints
	hasFlex := false
	totalMin := 0
	for _, c := range constraints {
		if isFlexType(c.Type) {
			hasFlex = true
			minSize, _, _, _ := flexParams(c)
			totalMin += minSize
		}
	}
	if hasFlex && remaining > 0 {
		if totalMin >= remaining {
			for i, c := range constraints {
				if isFlexType(c.Type) && remaining > 0 {
					minSize, _, _, _ := flexParams(c)
					give := min(minSize, remaining)
					sizes[i] += give
					remaining -= give
				}
			}
		} else {
			var stackFrozen [32]bool
			var stackShares [32]int
			var frozen []bool
			var shares []int
			if n <= 32 {
				frozen = stackFrozen[:n]
				shares = stackShares[:n]
			} else {
				frozen = make([]bool, n)
				shares = make([]int, n)
			}

			avail := remaining
			for {
				totalWeight := 0
				for i, c := range constraints {
					if isFlexType(c.Type) && !frozen[i] {
						_, _, w, _ := flexParams(c)
						totalWeight += w
					}
				}
				if totalWeight == 0 || avail <= 0 {
					break
				}

				allocated := 0
				for i, c := range constraints {
					if isFlexType(c.Type) && !frozen[i] {
						_, _, w, _ := flexParams(c)
						share := (avail * w) / totalWeight
						shares[i] = share
						allocated += share
					}
				}

				// Distribute rounding remainder to first unfrozen flex items
				rem := avail - allocated
				for i := 0; i < n && rem > 0; i++ {
					if isFlexType(constraints[i].Type) && !frozen[i] {
						shares[i]++
						rem--
					}
				}

				totalViolation := 0
				hasMinViolation := false
				hasMaxViolation := false
				for i, c := range constraints {
					if !isFlexType(c.Type) || frozen[i] {
						continue
					}
					minSize, maxSize, _, hasMax := flexParams(c)
					clamped := shares[i]
					if clamped < minSize {
						clamped = minSize
						hasMinViolation = true
					} else if hasMax && clamped > maxSize {
						clamped = maxSize
						hasMaxViolation = true
					}
					totalViolation += clamped - shares[i]
				}

				if !hasMinViolation && !hasMaxViolation {
					for i, c := range constraints {
						if isFlexType(c.Type) && !frozen[i] {
							sizes[i] += shares[i]
							avail -= shares[i]
						}
					}
					break
				}

				if totalViolation == 0 {
					for i, c := range constraints {
						if isFlexType(c.Type) && !frozen[i] {
							minSize, maxSize, _, hasMax := flexParams(c)
							clamped := shares[i]
							if clamped < minSize {
								clamped = minSize
							} else if hasMax && clamped > maxSize {
								clamped = maxSize
							}
							sizes[i] += clamped
							avail -= clamped
						}
					}
					break
				}

				for i, c := range constraints {
					if !isFlexType(c.Type) || frozen[i] {
						continue
					}
					minSize, maxSize, _, hasMax := flexParams(c)
					if totalViolation > 0 && shares[i] < minSize {
						sizes[i] += minSize
						avail -= minSize
						frozen[i] = true
					} else if totalViolation < 0 && hasMax && shares[i] > maxSize {
						sizes[i] += maxSize
						avail -= maxSize
						frozen[i] = true
					}
				}
			}
			remaining = avail
		}
	}

	// Pass 5: Construct destination rectangles
	currentOffset := 0
	for i, size := range sizes {
		if dir == Horizontal {
			dst[i] = buffer.Rect{
				X:      area.X + currentOffset,
				Y:      area.Y,
				Width:  size,
				Height: area.Height,
			}
		} else {
			dst[i] = buffer.Rect{
				X:      area.X,
				Y:      area.Y + currentOffset,
				Width:  area.Width,
				Height: size,
			}
		}
		currentOffset += size
	}

	return dst
}

func isFlexType(t ConstraintType) bool {
	return t == TypeFlex || t == TypeFlexMin || t == TypeFlexBounded
}

func flexParams(c Constraint) (minSize, maxSize, weight int, hasMax bool) {
	switch c.Type {
	case TypeFlex:
		weight = c.Val
		if weight <= 0 {
			weight = 1
		}
		return 0, 0, weight, false
	case TypeFlexMin:
		weight = c.Val2
		if weight <= 0 {
			weight = 1
		}
		return c.Val, 0, weight, false
	case TypeFlexBounded:
		weight = c.Val3
		if weight <= 0 {
			weight = 1
		}
		return c.Val, c.Val2, weight, true
	default:
		return 0, 0, 0, false
	}
}
