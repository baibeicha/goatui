package widgets

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
)

// MarkdownLineKind classifies parsed markdown lines for styled presentation.
type MarkdownLineKind int

const (
	MdText MarkdownLineKind = iota
	MdH1
	MdH2
	MdH3
	MdH4
	MdBlockquote
	MdBullet
	MdNumbered
	MdTaskUnchecked
	MdTaskChecked
	MdCodeFenceStart
	MdCodeLine
	MdCodeFenceEnd
	MdTable
	MdDivider
)

// FormattedMdLine represents a rendered line with visual attributes.
type FormattedMdLine struct {
	Kind   MarkdownLineKind
	Text   string
	Aux    string // Language tag for code fence, or original row
	Indent int
}

// MarkdownStyle specifies colors for markdown preview rendering.
type MarkdownStyle struct {
	Fg       cell.Color
	Bg       cell.Color
	H1Fg     cell.Color
	H2Fg     cell.Color
	BorderFg cell.Color
	CodeFg   cell.Color
	CodeBg   cell.Color
	MutedFg  cell.Color
	StringFg cell.Color
}

// DefaultMarkdownStyle returns sensible default colors for markdown rendering.
func DefaultMarkdownStyle() MarkdownStyle {
	return MarkdownStyle{
		Fg:       cell.RGB(220, 220, 220),
		Bg:       cell.RGB(25, 25, 35),
		H1Fg:     cell.RGB(245, 169, 127),
		H2Fg:     cell.RGB(196, 167, 231),
		BorderFg: cell.RGB(90, 95, 120),
		CodeFg:   cell.RGB(235, 111, 146),
		CodeBg:   cell.RGB(35, 38, 52),
		MutedFg:  cell.RGB(110, 115, 141),
		StringFg: cell.RGB(156, 207, 216),
	}
}

// MarkdownRenderer parses raw markdown text and renders a formatted terminal preview buffer.
type MarkdownRenderer struct {
	Lines []FormattedMdLine
}

// NewMarkdownRenderer parses markdown text into structured preview lines.
func NewMarkdownRenderer(rawText string) *MarkdownRenderer {
	mr := &MarkdownRenderer{}
	mr.Parse(rawText)
	return mr
}

// Parse converts raw markdown lines into FormattedMdLine slices.
func (mr *MarkdownRenderer) Parse(rawText string) {
	mr.Lines = nil
	scanner := bufio.NewScanner(strings.NewReader(rawText))
	inCodeFence := false
	codeLang := ""

	for scanner.Scan() {
		rawLine := scanner.Text()
		trimmed := strings.TrimSpace(rawLine)

		// Code fence toggle: ```lang
		if strings.HasPrefix(trimmed, "```") {
			if !inCodeFence {
				inCodeFence = true
				codeLang = strings.TrimPrefix(trimmed, "```")
				if codeLang == "" {
					codeLang = "code"
				}
				mr.Lines = append(mr.Lines, FormattedMdLine{
					Kind: MdCodeFenceStart,
					Aux:  codeLang,
				})
			} else {
				inCodeFence = false
				mr.Lines = append(mr.Lines, FormattedMdLine{
					Kind: MdCodeFenceEnd,
				})
			}
			continue
		}

		if inCodeFence {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdCodeLine,
				Text: rawLine,
				Aux:  codeLang,
			})
			continue
		}

		if trimmed == "" {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdText,
				Text: "",
			})
			continue
		}

		// Horizontal rule: --- or ***
		if trimmed == "---" || trimmed == "***" || trimmed == "___" {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdDivider,
			})
			continue
		}

		// Headers
		if strings.HasPrefix(rawLine, "# ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdH1,
				Text: strings.TrimPrefix(rawLine, "# "),
			})
			continue
		}
		if strings.HasPrefix(rawLine, "## ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdH2,
				Text: strings.TrimPrefix(rawLine, "## "),
			})
			continue
		}
		if strings.HasPrefix(rawLine, "### ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdH3,
				Text: strings.TrimPrefix(rawLine, "### "),
			})
			continue
		}
		if strings.HasPrefix(rawLine, "#### ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdH4,
				Text: strings.TrimPrefix(rawLine, "#### "),
			})
			continue
		}

		// Blockquotes: > quote
		if strings.HasPrefix(rawLine, "> ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdBlockquote,
				Text: strings.TrimPrefix(rawLine, "> "),
			})
			continue
		}

		// Checkboxes / Task lists
		if strings.HasPrefix(trimmed, "- [ ] ") || strings.HasPrefix(trimmed, "* [ ] ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdTaskUnchecked,
				Text: trimmed[6:],
			})
			continue
		}
		if strings.HasPrefix(trimmed, "- [x] ") || strings.HasPrefix(trimmed, "* [x] ") ||
			strings.HasPrefix(trimmed, "- [X] ") || strings.HasPrefix(trimmed, "* [X] ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdTaskChecked,
				Text: trimmed[6:],
			})
			continue
		}

		// Bullet lists: - item, * item, + item
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdBullet,
				Text: trimmed[2:],
			})
			continue
		}

		// Tables
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			mr.Lines = append(mr.Lines, FormattedMdLine{
				Kind: MdTable,
				Text: trimmed,
			})
			continue
		}

		// Standard paragraphs
		mr.Lines = append(mr.Lines, FormattedMdLine{
			Kind: MdText,
			Text: rawLine,
		})
	}
}

// Render writes formatted markdown content into a GoatUI buffer.
func (mr *MarkdownRenderer) Render(buf *buffer.Buffer, startX, startY, width, height, scrollY int, st MarkdownStyle) {
	if buf == nil || width < 4 || height < 2 {
		return
	}
	if scrollY < 0 {
		scrollY = 0
	}

	maxX := startX + width - 2

	for y := 0; y < height; y++ {
		lineIdx := scrollY + y
		screenY := startY + y
		if screenY < 0 || screenY >= buf.Height() {
			continue
		}

		// Clear row background
		for x := 0; x < width; x++ {
			buf.SetRune(startX+x, screenY, ' ', st.Fg, st.Bg, cell.AttrNone)
		}

		if lineIdx < 0 || lineIdx >= len(mr.Lines) {
			continue
		}

		md := mr.Lines[lineIdx]

		switch md.Kind {
		case MdH1:
			headerText := " " + strings.ToUpper(md.Text) + " "
			drawMdRunes(buf, startX+2, screenY, maxX, headerText, st.Bg, st.H1Fg, cell.AttrBold)

		case MdH2:
			title := "## " + md.Text
			drawMdRunes(buf, startX+2, screenY, maxX, title, st.H2Fg, st.Bg, cell.AttrBold)

		case MdH3, MdH4:
			currX := drawMdRunes(buf, startX+1, screenY, maxX, "▸ ", st.H2Fg, st.Bg, cell.AttrNone)
			drawMdRunes(buf, currX, screenY, maxX, md.Text, st.Fg, st.Bg, cell.AttrBold)

		case MdBlockquote:
			buf.SetRune(startX+1, screenY, '│', st.MutedFg, st.Bg, cell.AttrNone)
			drawMdInline(buf, startX+3, screenY, maxX, md.Text, st.MutedFg, st.Bg, cell.AttrItalic, st)

		case MdBullet:
			currX := drawMdRunes(buf, startX+2, screenY, maxX, "• ", st.H2Fg, st.Bg, cell.AttrNone)
			drawMdInline(buf, currX, screenY, maxX, md.Text, st.Fg, st.Bg, cell.AttrNone, st)

		case MdTaskUnchecked:
			currX := drawMdRunes(buf, startX+2, screenY, maxX, "○ ", st.MutedFg, st.Bg, cell.AttrNone)
			drawMdInline(buf, currX+1, screenY, maxX, md.Text, st.Fg, st.Bg, cell.AttrNone, st)

		case MdTaskChecked:
			currX := drawMdRunes(buf, startX+2, screenY, maxX, "● ", st.StringFg, st.Bg, cell.AttrBold)
			drawMdInline(buf, currX+1, screenY, maxX, md.Text, st.Fg, st.Bg, cell.AttrNone, st)

		case MdCodeFenceStart:
			tag := fmt.Sprintf("┌──  %s  ", md.Aux)
			currX := drawMdRunes(buf, startX+2, screenY, maxX, tag, st.BorderFg, st.Bg, cell.AttrNone)
			for x := currX; x < maxX; x++ {
				buf.SetRune(x, screenY, '─', st.BorderFg, st.Bg, cell.AttrNone)
			}
			buf.SetRune(maxX, screenY, '┐', st.BorderFg, st.Bg, cell.AttrNone)

		case MdCodeLine:
			buf.SetRune(startX+2, screenY, '│', st.BorderFg, st.Bg, cell.AttrNone)
			for x := startX + 3; x < maxX; x++ {
				buf.SetRune(x, screenY, ' ', st.CodeFg, st.CodeBg, cell.AttrNone)
			}
			drawMdRunes(buf, startX+3, screenY, maxX, md.Text, st.CodeFg, st.CodeBg, cell.AttrNone)
			buf.SetRune(maxX, screenY, '│', st.BorderFg, st.Bg, cell.AttrNone)

		case MdCodeFenceEnd:
			for col := 0; col < width-4; col++ {
				buf.SetRune(startX+2+col, screenY, '─', st.BorderFg, st.Bg, cell.AttrNone)
			}
			buf.SetRune(startX+2, screenY, '└', st.BorderFg, st.Bg, cell.AttrNone)
			buf.SetRune(maxX, screenY, '┘', st.BorderFg, st.Bg, cell.AttrNone)

		case MdDivider:
			for col := 0; col < width-4; col++ {
				buf.SetRune(startX+2+col, screenY, '─', st.BorderFg, st.Bg, cell.AttrNone)
			}

		case MdTable:
			currX := startX + 2
			for _, r := range md.Text {
				rw := buffer.RuneWidth(r)
				if rw == 0 {
					continue
				}
				if currX+rw > maxX {
					break
				}
				cColor := st.Fg
				if r == '|' || r == '-' || r == ':' {
					cColor = st.BorderFg
				}
				buf.SetRune(currX, screenY, r, cColor, st.Bg, cell.AttrNone)
				currX += rw
			}

		default: // MdText
			drawMdInline(buf, startX+2, screenY, maxX, md.Text, st.Fg, st.Bg, cell.AttrNone, st)
		}
	}
}

func drawMdRunes(buf *buffer.Buffer, x, y, maxX int, text string, fg, bg cell.Color, mod cell.Modifier) int {
	currX := x
	for _, r := range text {
		rw := buffer.RuneWidth(r)
		if rw == 0 {
			continue
		}
		if currX+rw > maxX {
			break
		}
		buf.SetRune(currX, y, r, fg, bg, mod)
		currX += rw
	}
	return currX
}

func drawMdInline(buf *buffer.Buffer, x, y, maxX int, text string, fg, bg cell.Color, baseMod cell.Modifier, st MarkdownStyle) int {
	runes := []rune(text)
	currX := x
	i := 0
	for i < len(runes) && currX < maxX {
		// Inline `code`
		if runes[i] == '`' {
			end := -1
			for j := i + 1; j < len(runes); j++ {
				if runes[j] == '`' {
					end = j
					break
				}
			}
			if end > i+1 {
				currX = drawMdRunes(buf, currX, y, maxX, string(runes[i+1:end]), st.CodeFg, st.CodeBg, cell.AttrNone)
				i = end + 1
				continue
			}
		}

		// Inline **bold**
		if i+1 < len(runes) && runes[i] == '*' && runes[i+1] == '*' {
			end := -1
			for j := i + 2; j+1 < len(runes); j++ {
				if runes[j] == '*' && runes[j+1] == '*' {
					end = j
					break
				}
			}
			if end > i+2 {
				currX = drawMdRunes(buf, currX, y, maxX, string(runes[i+2:end]), fg, bg, baseMod|cell.AttrBold)
				i = end + 2
				continue
			}
		}

		// Inline *italic*
		if runes[i] == '*' {
			end := -1
			for j := i + 1; j < len(runes); j++ {
				if runes[j] == '*' {
					end = j
					break
				}
			}
			if end > i+1 {
				currX = drawMdRunes(buf, currX, y, maxX, string(runes[i+1:end]), fg, bg, baseMod|cell.AttrItalic)
				i = end + 1
				continue
			}
		}

		r := runes[i]
		rw := buffer.RuneWidth(r)
		i++
		if rw == 0 {
			continue
		}
		if currX+rw > maxX {
			break
		}
		buf.SetRune(currX, y, r, fg, bg, baseMod)
		currX += rw
	}
	return currX
}
