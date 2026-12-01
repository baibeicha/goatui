package widgets

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/tea"
)

// TextArea is a multi-line editable text widget with vertical/horizontal scrolling,
// keyboard navigation, mouse support, and optional line numbers.
type TextArea struct {
	lines           [][]rune
	cursorRow       int
	cursorCol       int
	desiredCol      int
	scrollY         int
	scrollX         int
	focused         bool
	readOnly        bool
	showLineNumbers bool
	tabWidth        int
	placeholder     string

	textStyle       style.Style
	cursorStyle     style.Style
	lineNumberStyle style.Style

	lastWidth  int
	lastHeight int
	onChange   func(value string)
}

// NewTextArea creates a new multi-line TextArea widget.
func NewTextArea() *TextArea {
	return &TextArea{
		lines:           [][]rune{nil},
		focused:         true,
		tabWidth:        4,
		textStyle:       style.NewStyle(),
		cursorStyle:     style.NewStyle().Reverse(true),
		lineNumberStyle: style.NewStyle().Foreground(cell.ColorHex("#6C7086")),
	}
}

// Focus gives keyboard focus to the text area (implements tea.Focusable).
func (ta *TextArea) Focus() {
	ta.focused = true
}

// Blur removes keyboard focus from the text area (implements tea.Focusable).
func (ta *TextArea) Blur() {
	ta.focused = false
}

// Focused returns whether the text area currently has focus (implements tea.Focusable).
func (ta *TextArea) Focused() bool {
	return ta.focused
}

// SetFocused sets the focus state and returns the TextArea for chaining.
func (ta *TextArea) SetFocused(focused bool) *TextArea {
	ta.focused = focused
	return ta
}

// SetPlaceholder configures ghost text displayed when empty and unfocused.
func (ta *TextArea) SetPlaceholder(ph string) *TextArea {
	ta.placeholder = ph
	return ta
}

// SetShowLineNumbers toggles line number gutter display.
func (ta *TextArea) SetShowLineNumbers(show bool) *TextArea {
	ta.showLineNumbers = show
	return ta
}

// SetTabWidth sets the number of spaces inserted on Tab (default 4).
func (ta *TextArea) SetTabWidth(w int) *TextArea {
	if w > 0 {
		ta.tabWidth = w
	}
	return ta
}

// SetReadOnly enables or disables editing while keeping navigation active.
func (ta *TextArea) SetReadOnly(ro bool) *TextArea {
	ta.readOnly = ro
	return ta
}

// SetTextStyle configures the text style.
func (ta *TextArea) SetTextStyle(s style.Style) *TextArea {
	ta.textStyle = s
	return ta
}

// SetCursorStyle configures the cursor style.
func (ta *TextArea) SetCursorStyle(s style.Style) *TextArea {
	ta.cursorStyle = s
	return ta
}

// SetLineNumberStyle configures the line number gutter style.
func (ta *TextArea) SetLineNumberStyle(s style.Style) *TextArea {
	ta.lineNumberStyle = s
	return ta
}

// SetOnChange registers a callback invoked whenever text content changes.
func (ta *TextArea) SetOnChange(fn func(value string)) *TextArea {
	ta.onChange = fn
	return ta
}

// Value returns the full multi-line text joined by '\n'.
func (ta *TextArea) Value() string {
	parts := make([]string, len(ta.lines))
	for i, line := range ta.lines {
		parts[i] = string(line)
	}
	return strings.Join(parts, "\n")
}

// SetValue replaces the text content and moves the cursor to the end.
func (ta *TextArea) SetValue(s string) *TextArea {
	normalized := strings.ReplaceAll(s, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")
	ta.lines = make([][]rune, len(rawLines))
	for i, l := range rawLines {
		ta.lines[i] = []rune(l)
	}
	if len(ta.lines) == 0 {
		ta.lines = [][]rune{nil}
	}
	ta.cursorRow = len(ta.lines) - 1
	ta.cursorCol = len(ta.lines[ta.cursorRow])
	ta.desiredCol = ta.cursorCol
	ta.scrollX = 0
	ta.scrollY = 0
	ta.notifyChanged()
	return ta
}

// LineCount returns the total number of lines in the editor.
func (ta *TextArea) LineCount() int {
	return len(ta.lines)
}

// Cursor returns the current (row, col) cursor coordinates in runes.
func (ta *TextArea) Cursor() (int, int) {
	return ta.cursorRow, ta.cursorCol
}

// ScrollOffset returns the current (scrollY, scrollX) viewport offsets.
func (ta *TextArea) ScrollOffset() (int, int) {
	return ta.scrollY, ta.scrollX
}

// SetCursor moves the cursor to (row, col), clamped to valid bounds.
func (ta *TextArea) SetCursor(row, col int) *TextArea {
	if len(ta.lines) == 0 {
		ta.lines = [][]rune{nil}
	}
	if row < 0 {
		row = 0
	}
	if row >= len(ta.lines) {
		row = len(ta.lines) - 1
	}
	if col < 0 {
		col = 0
	}
	if col > len(ta.lines[row]) {
		col = len(ta.lines[row])
	}
	ta.cursorRow = row
	ta.cursorCol = col
	ta.desiredCol = col
	return ta
}

func (ta *TextArea) notifyChanged() {
	if ta.onChange != nil {
		ta.onChange(ta.Value())
	}
}

func (ta *TextArea) clampCursor() {
	if len(ta.lines) == 0 {
		ta.lines = [][]rune{nil}
	}
	if ta.cursorRow < 0 {
		ta.cursorRow = 0
	}
	if ta.cursorRow >= len(ta.lines) {
		ta.cursorRow = len(ta.lines) - 1
	}
	if ta.cursorCol < 0 {
		ta.cursorCol = 0
	}
	if ta.cursorCol > len(ta.lines[ta.cursorRow]) {
		ta.cursorCol = len(ta.lines[ta.cursorRow])
	}
}

func (ta *TextArea) visualCol(row, col int) int {
	if row < 0 || row >= len(ta.lines) {
		return 0
	}
	line := ta.lines[row]
	if col > len(line) {
		col = len(line)
	}
	w := 0
	for i := 0; i < col; i++ {
		w += buffer.RuneWidth(line[i])
	}
	return w
}

// InsertString inserts multi-line or single-line text at the current cursor position.
func (ta *TextArea) InsertString(s string) *TextArea {
	if s == "" || ta.readOnly {
		return ta
	}
	ta.clampCursor()
	normalized := strings.ReplaceAll(s, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	parts := strings.Split(normalized, "\n")

	curLine := ta.lines[ta.cursorRow]
	before := make([]rune, ta.cursorCol)
	copy(before, curLine[:ta.cursorCol])
	after := make([]rune, len(curLine)-ta.cursorCol)
	copy(after, curLine[ta.cursorCol:])

	if len(parts) == 1 {
		ins := []rune(parts[0])
		newLine := make([]rune, 0, len(before)+len(ins)+len(after))
		newLine = append(newLine, before...)
		newLine = append(newLine, ins...)
		newLine = append(newLine, after...)
		ta.lines[ta.cursorRow] = newLine
		ta.cursorCol += len(ins)
		ta.desiredCol = ta.cursorCol
		ta.notifyChanged()
		return ta
	}

	firstLine := append(before, []rune(parts[0])...)
	lastPart := []rune(parts[len(parts)-1])
	newCursorCol := len(lastPart)
	lastLine := append(lastPart, after...)

	inserted := make([][]rune, 0, len(parts))
	inserted = append(inserted, firstLine)
	for i := 1; i < len(parts)-1; i++ {
		inserted = append(inserted, []rune(parts[i]))
	}
	inserted = append(inserted, lastLine)

	newLines := make([][]rune, 0, len(ta.lines)+len(parts)-1)
	newLines = append(newLines, ta.lines[:ta.cursorRow]...)
	newLines = append(newLines, inserted...)
	newLines = append(newLines, ta.lines[ta.cursorRow+1:]...)

	ta.lines = newLines
	ta.cursorRow += len(parts) - 1
	ta.cursorCol = newCursorCol
	ta.desiredCol = ta.cursorCol
	ta.notifyChanged()
	return ta
}

// HandleKey processes keyboard navigation and editing events.
func (ta *TextArea) HandleKey(k input.Key) bool {
	if !ta.focused || k.IsRelease() {
		return false
	}
	ta.clampCursor()

	isCtrl := k.HasCtrl()
	isAlt := k.HasAlt()
	isSuper := k.HasSuper()

	if isCtrl && !isAlt && !isSuper {
		switch k.Type {
		case input.KeyHome:
			ta.cursorRow = 0
			ta.cursorCol = 0
			ta.desiredCol = 0
			return true
		case input.KeyEnd:
			ta.cursorRow = len(ta.lines) - 1
			ta.cursorCol = len(ta.lines[ta.cursorRow])
			ta.desiredCol = ta.cursorCol
			return true
		case input.KeyRune:
			switch unicode.ToLower(k.Rune) {
			case 'a':
				ta.cursorCol = 0
				ta.desiredCol = 0
				return true
			case 'e':
				ta.cursorCol = len(ta.lines[ta.cursorRow])
				ta.desiredCol = ta.cursorCol
				return true
			case 'k':
				if !ta.readOnly && ta.cursorCol < len(ta.lines[ta.cursorRow]) {
					ta.lines[ta.cursorRow] = ta.lines[ta.cursorRow][:ta.cursorCol]
					ta.notifyChanged()
					return true
				}
			case 'u':
				if !ta.readOnly && ta.cursorCol > 0 {
					ta.lines[ta.cursorRow] = ta.lines[ta.cursorRow][ta.cursorCol:]
					ta.cursorCol = 0
					ta.desiredCol = 0
					ta.notifyChanged()
					return true
				}
			}
		}
	}

	pageStep := ta.lastHeight
	if pageStep <= 0 {
		pageStep = 10
	}

	switch k.Type {
	case input.KeyLeft:
		if ta.cursorCol > 0 {
			ta.cursorCol--
			ta.desiredCol = ta.cursorCol
			return true
		} else if ta.cursorRow > 0 {
			ta.cursorRow--
			ta.cursorCol = len(ta.lines[ta.cursorRow])
			ta.desiredCol = ta.cursorCol
			return true
		}
		return false

	case input.KeyRight:
		if ta.cursorCol < len(ta.lines[ta.cursorRow]) {
			ta.cursorCol++
			ta.desiredCol = ta.cursorCol
			return true
		} else if ta.cursorRow < len(ta.lines)-1 {
			ta.cursorRow++
			ta.cursorCol = 0
			ta.desiredCol = 0
			return true
		}
		return false

	case input.KeyUp:
		if ta.cursorRow > 0 {
			ta.cursorRow--
			ta.cursorCol = min(ta.desiredCol, len(ta.lines[ta.cursorRow]))
			return true
		}
		return false

	case input.KeyDown:
		if ta.cursorRow < len(ta.lines)-1 {
			ta.cursorRow++
			ta.cursorCol = min(ta.desiredCol, len(ta.lines[ta.cursorRow]))
			return true
		}
		return false

	case input.KeyHome:
		ta.cursorCol = 0
		ta.desiredCol = 0
		return true

	case input.KeyEnd:
		ta.cursorCol = len(ta.lines[ta.cursorRow])
		ta.desiredCol = ta.cursorCol
		return true

	case input.KeyPgUp:
		if ta.cursorRow > 0 {
			ta.cursorRow = max(0, ta.cursorRow-pageStep)
			ta.cursorCol = min(ta.desiredCol, len(ta.lines[ta.cursorRow]))
			return true
		}
		return false

	case input.KeyPgDown:
		if ta.cursorRow < len(ta.lines)-1 {
			ta.cursorRow = min(len(ta.lines)-1, ta.cursorRow+pageStep)
			ta.cursorCol = min(ta.desiredCol, len(ta.lines[ta.cursorRow]))
			return true
		}
		return false

	case input.KeyEnter:
		if ta.readOnly {
			return false
		}
		cur := ta.lines[ta.cursorRow]
		before := make([]rune, ta.cursorCol)
		copy(before, cur[:ta.cursorCol])
		after := make([]rune, len(cur)-ta.cursorCol)
		copy(after, cur[ta.cursorCol:])

		newLines := make([][]rune, 0, len(ta.lines)+1)
		newLines = append(newLines, ta.lines[:ta.cursorRow]...)
		newLines = append(newLines, before, after)
		newLines = append(newLines, ta.lines[ta.cursorRow+1:]...)

		ta.lines = newLines
		ta.cursorRow++
		ta.cursorCol = 0
		ta.desiredCol = 0
		ta.notifyChanged()
		return true

	case input.KeyBackspace:
		if ta.readOnly {
			return false
		}
		if ta.cursorCol > 0 {
			cur := ta.lines[ta.cursorRow]
			ta.lines[ta.cursorRow] = append(cur[:ta.cursorCol-1], cur[ta.cursorCol:]...)
			ta.cursorCol--
			ta.desiredCol = ta.cursorCol
			ta.notifyChanged()
			return true
		} else if ta.cursorRow > 0 {
			prev := ta.lines[ta.cursorRow-1]
			cur := ta.lines[ta.cursorRow]
			joinCol := len(prev)
			merged := make([]rune, 0, len(prev)+len(cur))
			merged = append(merged, prev...)
			merged = append(merged, cur...)

			ta.lines[ta.cursorRow-1] = merged
			ta.lines = append(ta.lines[:ta.cursorRow], ta.lines[ta.cursorRow+1:]...)
			ta.cursorRow--
			ta.cursorCol = joinCol
			ta.desiredCol = joinCol
			ta.notifyChanged()
			return true
		}
		return false

	case input.KeyDelete:
		if ta.readOnly {
			return false
		}
		cur := ta.lines[ta.cursorRow]
		if ta.cursorCol < len(cur) {
			ta.lines[ta.cursorRow] = append(cur[:ta.cursorCol], cur[ta.cursorCol+1:]...)
			ta.desiredCol = ta.cursorCol
			ta.notifyChanged()
			return true
		} else if ta.cursorRow < len(ta.lines)-1 {
			next := ta.lines[ta.cursorRow+1]
			merged := make([]rune, 0, len(cur)+len(next))
			merged = append(merged, cur...)
			merged = append(merged, next...)
			ta.lines[ta.cursorRow] = merged
			ta.lines = append(ta.lines[:ta.cursorRow+1], ta.lines[ta.cursorRow+2:]...)
			ta.notifyChanged()
			return true
		}
		return false

	case input.KeyTab:
		if ta.readOnly || isCtrl || isAlt || isSuper {
			return false
		}
		spaces := strings.Repeat(" ", ta.tabWidth)
		ta.InsertString(spaces)
		return true

	case input.KeySpace:
		if ta.readOnly || isCtrl || isAlt || isSuper {
			return false
		}
		ta.insertRuneAtCursor(' ')
		return true

	case input.KeyRune:
		if ta.readOnly || k.Rune == 0 || isCtrl || isAlt || isSuper {
			return false
		}
		ta.insertRuneAtCursor(k.Rune)
		return true
	}

	return false
}

func (ta *TextArea) insertRuneAtCursor(r rune) {
	cur := ta.lines[ta.cursorRow]
	updated := make([]rune, 0, len(cur)+1)
	updated = append(updated, cur[:ta.cursorCol]...)
	updated = append(updated, r)
	updated = append(updated, cur[ta.cursorCol:]...)
	ta.lines[ta.cursorRow] = updated
	ta.cursorCol++
	ta.desiredCol = ta.cursorCol
	ta.notifyChanged()
}

func (ta *TextArea) gutterWidth() int {
	if !ta.showLineNumbers {
		return 0
	}
	digits := len(fmt.Sprintf("%d", max(1, len(ta.lines))))
	return digits + 3 // "<num> │ "
}

// HandleMouse processes mouse scrolling and click-to-position cursor inside area.
func (ta *TextArea) HandleMouse(msg tea.MouseMsg, area buffer.Rect) bool {
	if area.IsEmpty() || !area.Contains(msg.X, msg.Y) {
		return false
	}

	if msg.Button == input.MouseWheelUp {
		ta.scrollY = max(0, ta.scrollY-3)
		return true
	}
	if msg.Button == input.MouseWheelDown {
		maxScroll := max(0, len(ta.lines)-max(1, area.Height))
		ta.scrollY = min(maxScroll, ta.scrollY+3)
		return true
	}

	if msg.Action == input.MousePress && msg.Button == input.MouseLeft {
		ta.Focus()
		targetRow := ta.scrollY + (msg.Y - area.Y)
		if targetRow < 0 {
			targetRow = 0
		}
		if targetRow >= len(ta.lines) {
			targetRow = len(ta.lines) - 1
		}

		gutterW := ta.gutterWidth()
		relX := msg.X - (area.X + gutterW)
		if relX < 0 {
			relX = 0
		}
		targetVisualX := ta.scrollX + relX

		line := ta.lines[targetRow]
		currX := 0
		targetCol := 0
		for i, r := range line {
			rw := buffer.RuneWidth(r)
			if rw > 0 && currX+rw > targetVisualX {
				break
			}
			currX += rw
			targetCol = i + 1
		}

		ta.cursorRow = targetRow
		ta.cursorCol = targetCol
		ta.desiredCol = targetCol
		return true
	}

	return false
}

// Draw renders the multi-line text area into buf within area.
func (ta *TextArea) Draw(buf *buffer.Buffer, area buffer.Rect) {
	if buf == nil || area.IsEmpty() {
		return
	}

	ta.lastWidth = area.Width
	ta.lastHeight = area.Height
	ta.clampCursor()

	gutterW := ta.gutterWidth()
	if gutterW >= area.Width {
		gutterW = 0
	}
	textX := area.X + gutterW
	textW := area.Width - gutterW
	if textW <= 0 {
		return
	}

	// Vertical scroll adjustment to keep cursorRow visible
	if ta.cursorRow < ta.scrollY {
		ta.scrollY = ta.cursorRow
	} else if ta.cursorRow >= ta.scrollY+area.Height {
		ta.scrollY = ta.cursorRow - area.Height + 1
	}
	maxScrollY := max(0, len(ta.lines)-area.Height)
	if ta.scrollY > maxScrollY {
		ta.scrollY = maxScrollY
	}
	if ta.scrollY < 0 {
		ta.scrollY = 0
	}

	// Horizontal scroll adjustment (in display columns)
	curVisualCol := ta.visualCol(ta.cursorRow, ta.cursorCol)
	cursorWidth := 1
	curLine := ta.lines[ta.cursorRow]
	if ta.cursorCol < len(curLine) {
		if w := buffer.RuneWidth(curLine[ta.cursorCol]); w > 0 {
			cursorWidth = w
		}
	}
	if curVisualCol < ta.scrollX {
		ta.scrollX = curVisualCol
	} else if curVisualCol+cursorWidth > ta.scrollX+textW {
		ta.scrollX = curVisualCol + cursorWidth - textW
	}
	if ta.scrollX < 0 {
		ta.scrollX = 0
	}

	textFg := ta.textStyle.GetFg()
	textBg := ta.textStyle.GetBg()
	textMod := ta.textStyle.GetModifier()
	gutterFg := ta.lineNumberStyle.GetFg()
	gutterBg := ta.lineNumberStyle.GetBg()
	if gutterBg.IsDefault() {
		gutterBg = textBg
	}

	// Clear area background
	buf.Fill(area, cell.Cell{
		Rune:     ' ',
		Width:    1,
		FgType:   textFg.Type,
		BgType:   textBg.Type,
		Fg:       textFg.Value,
		Bg:       textBg.Value,
		Modifier: textMod,
	})

	isEmpty := len(ta.lines) == 1 && len(ta.lines[0]) == 0
	if isEmpty && ta.placeholder != "" && !ta.focused {
		phRect := buffer.NewRect(textX, area.Y, textW, 1)
		buf.SetStringAligned(phRect, ta.placeholder, buffer.AlignLeft, cell.ColorHex("#626262"), textBg, cell.AttrItalic)
		return
	}

	digits := 0
	if gutterW > 0 {
		digits = gutterW - 3
	}

	for rowOff := 0; rowOff < area.Height; rowOff++ {
		lineIdx := ta.scrollY + rowOff
		y := area.Y + rowOff
		if lineIdx >= len(ta.lines) {
			break
		}

		if gutterW > 0 {
			gutterStr := fmt.Sprintf("%*d │ ", digits, lineIdx+1)
			gx := area.X
			for _, r := range gutterStr {
				rw := buffer.RuneWidth(r)
				if rw == 0 {
					continue
				}
				if gx+rw > textX {
					break
				}
				buf.SetRune(gx, y, r, gutterFg, gutterBg, cell.AttrDim)
				gx += rw
			}
		}

		// Render visible slice of line horizontally scrolled by ta.scrollX
		line := ta.lines[lineIdx]
		visualPos := 0
		for _, r := range line {
			rw := buffer.RuneWidth(r)
			if rw == 0 {
				continue
			}
			if visualPos+rw <= ta.scrollX {
				visualPos += rw
				continue
			}
			if visualPos < ta.scrollX {
				// Wide character partially clipped on left edge
				visualPos += rw
				continue
			}
			relX := visualPos - ta.scrollX
			if relX+rw > textW {
				break
			}
			buf.SetRune(textX+relX, y, r, textFg, textBg, textMod)
			visualPos += rw
		}
	}

	// Draw cursor if focused
	if ta.focused && ta.cursorRow >= ta.scrollY && ta.cursorRow < ta.scrollY+area.Height {
		cursorScreenY := area.Y + (ta.cursorRow - ta.scrollY)
		cursorScreenX := textX + (curVisualCol - ta.scrollX)
		if cursorScreenX >= textX && cursorScreenX < area.Right() {
			cursorRune := ' '
			for j := ta.cursorCol; j < len(curLine); j++ {
				if buffer.RuneWidth(curLine[j]) > 0 {
					cursorRune = curLine[j]
					break
				}
			}
			cFg := ta.cursorStyle.GetFg()
			if cFg.IsDefault() {
				cFg = textFg
			}
			cBg := ta.cursorStyle.GetBg()
			if cBg.IsDefault() {
				cBg = textBg
			}
			cMod := ta.cursorStyle.GetModifier()
			if cMod == cell.AttrNone {
				cMod = cell.AttrReverse
			}
			buf.SetRune(cursorScreenX, cursorScreenY, cursorRune, cFg, cBg, cMod)
		}
	}
}
