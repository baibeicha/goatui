package buffer

import "unicode/utf8"

// RuneWidth returns the terminal cell display width for a given rune.
// Returns 0 for non-spacing/combining marks, 1 for normal characters,
// and 2 for East Asian Wide / Emoji characters.
func RuneWidth(r rune) int {
	// Fast-path: printable ASCII
	if r >= 0x20 && r < 0x7F {
		return 1
	}
	if r < 0x20 || (r >= 0x7F && r < 0xA0) {
		return 0
	}

	// Zero-width combining and formatting characters
	if isZeroWidth(r) {
		return 0
	}

	if r == 0xFE0E || r == 0xFE0F {
		return 0
	}

	// Wide characters (CJK, Fullwidth, Emoji)
	if isWide(r) {
		return 2
	}

	return 1
}

// StringWidth returns the total visual cell width of a UTF-8 string using RuneWidth,
// treating multi-rune grapheme clusters (ZWJ sequences, combining marks, skin-tone modifiers)
// as a single visual glyph.
func StringWidth(s string) int {
	w := 0
	i := 0
	for i < len(s) {
		b := s[i]
		if b < 0x80 {
			if b >= 0x20 && b != 0x7F {
				if i+1 >= len(s) || s[i+1] < 0x80 {
					w++
					i++
					continue
				}
			} else {
				i++
				continue
			}
		}
		next, cw, _ := nextGrapheme(s, i)
		w += cw
		i = next
	}
	return w
}

// nextGrapheme scans one grapheme cluster starting at byte offset i in s.
// It returns the end byte offset, visual cell width (0, 1, or 2), and whether the cluster spans multiple runes.
func nextGrapheme(s string, i int) (end int, width int, isMultiRune bool) {
	var r0 rune
	var sz0 int
	if s[i] < 0x80 {
		r0 = rune(s[i])
		sz0 = 1
	} else {
		r0, sz0 = utf8.DecodeRuneInString(s[i:])
	}
	end = i + sz0

	if r0 < 0x20 || (r0 >= 0x7F && r0 < 0xA0) {
		return end, 0, false
	}

	w := RuneWidth(r0)
	if w == 0 {
		return end, 0, false
	}

	// Pair Regional Indicator symbols (e.g. flag emojis) into a single width-2 cluster.
	if isRegionalIndicator(r0) && end < len(s) && s[end] >= 0x80 {
		r1, sz1 := utf8.DecodeRuneInString(s[end:])
		if isRegionalIndicator(r1) {
			end += sz1
			w = 2
			isMultiRune = true
		}
	}

	for end < len(s) {
		if s[end] < 0x80 {
			break
		}
		r, sz := utf8.DecodeRuneInString(s[end:])
		if r == 0x200D { // Zero Width Joiner
			end += sz
			isMultiRune = true
			if end < len(s) {
				var nr rune
				var nsz int
				if s[end] < 0x80 {
					nr = rune(s[end])
					nsz = 1
				} else {
					nr, nsz = utf8.DecodeRuneInString(s[end:])
				}
				if nr >= 0x20 && nr != 0x7F && !(nr >= 0x80 && nr <= 0x9F) {
					end += nsz
					if nw := RuneWidth(nr); nw > w {
						w = nw
					}
				}
			}
			continue
		}
		if isClusterExtender(r) {
			end += sz
			isMultiRune = true
			if r == 0x20E3 { // Combining enclosing keycap
				w = 2
			}
			continue
		}
		break
	}

	return end, w, isMultiRune
}

func isRegionalIndicator(r rune) bool {
	return r >= 0x1F1E6 && r <= 0x1F1FF
}

func isClusterExtender(r rune) bool {
	if (r >= 0x0300 && r <= 0x036F) || // Combining Diacritical Marks
		(r >= 0x0483 && r <= 0x0489) || // Cyrillic Combining Marks
		(r >= 0x0591 && r <= 0x05BD || r == 0x05BF || (r >= 0x05C1 && r <= 0x05C2) || (r >= 0x05C4 && r <= 0x05C5) || r == 0x05C7) || // Hebrew
		(r >= 0x0610 && r <= 0x061A || (r >= 0x064B && r <= 0x065F) || r == 0x0670) || // Arabic
		(r >= 0x1AB0 && r <= 0x1AFF) || // Combining Diacritical Marks Extended
		(r >= 0x1DC0 && r <= 0x1DFF) || // Combining Diacritical Marks Supplement
		(r >= 0x20D0 && r <= 0x20FF) || // Combining Diacritical Marks for Symbols
		(r >= 0xFE00 && r <= 0xFE0F) || // Variation Selectors
		(r >= 0xFE20 && r <= 0xFE2F) || // Combining Half Marks
		(r >= 0x1F3FB && r <= 0x1F3FF) || // Emoji skin-tone modifiers
		(r >= 0xE0020 && r <= 0xE007F) || // Tags (subdivision flags)
		(r >= 0xE0100 && r <= 0xE01EF) || // Variation Selectors Supplement
		r == 0x200C { // ZWNJ
		return true
	}
	return false
}

func isZeroWidth(r rune) bool {
	if r >= 0x0300 && r <= 0x036F { // Combining Diacritical Marks
		return true
	}
	if r >= 0x0483 && r <= 0x0489 { // Cyrillic Combining Marks
		return true
	}
	if r >= 0x0591 && r <= 0x05BD || r == 0x05BF || r >= 0x05C1 && r <= 0x05C2 || r >= 0x05C4 && r <= 0x05C5 || r == 0x05C7 { // Hebrew
		return true
	}
	if r >= 0x0610 && r <= 0x061A || r >= 0x064B && r <= 0x065F || r == 0x0670 { // Arabic
		return true
	}
	if r >= 0x1DC0 && r <= 0x1DFF || r >= 0x20D0 && r <= 0x20FF || r >= 0xFE20 && r <= 0xFE2F { // Combining marks
		return true
	}
	if r >= 0x200B && r <= 0x200F { // Zero-width spaces and formatting
		return true
	}
	if r == 0x2028 || r == 0x2029 || (r >= 0x202A && r <= 0x202E) { // Directional formatting
		return true
	}
	if r == 0x2060 || r == 0xFEFF { // Word joiner / BOM
		return true
	}
	return false
}

func isWide(r rune) bool {
	// Hangul Jamo, CJK Radicals, Kangxi, Ideographic Description
	if r >= 0x1100 && (r <= 0x115F || r == 0x2329 || r == 0x232A ||
		(r >= 0x2E80 && r <= 0xA4CF && r != 0x303F) ||
		(r >= 0xAC00 && r <= 0xD7A3)) {
		return true
	}

	// CJK Compatibility, Enclosed, Ideographs
	if r >= 0xF900 && r <= 0xFAFF || (r >= 0xFE10 && r <= 0xFE19) ||
		(r >= 0xFE30 && r <= 0xFE6F) || (r >= 0xFF01 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) {
		return true
	}

	// Plane 2 & 3 CJK Unified Ideographs
	if r >= 0x20000 && r <= 0x3FFFD {
		return true
	}

	// Emoji ranges
	if (r >= 0x1F300 && r <= 0x1F64F) || // Misc Symbols & Pictographs, Emoticons
		(r >= 0x1F680 && r <= 0x1F6FF) || // Transport and Map
		(r >= 0x1F900 && r <= 0x1F9FF) || // Supplemental Symbols
		(r >= 0x1FA00 && r <= 0x1FAFF) { // Chess, Symbols & Pictographs Extended-A
		return true
	}

	return false
}
