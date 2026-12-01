package widgets

import (
	"bytes"
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/tea"
)

// Compile-time assertions for tea.Focusable on interactive widgets.
var (
	_ tea.Focusable = (*Button)(nil)
	_ tea.Focusable = (*Checkbox)(nil)
	_ tea.Focusable = (*RadioButton)(nil)
	_ tea.Focusable = (*Select)(nil)
	_ tea.Focusable = (*Slider)(nil)
	_ tea.Focusable = (*Tabs)(nil)
	_ tea.Focusable = (*TreeView)(nil)
	_ tea.Focusable = (*VirtualList)(nil)
	_ tea.Focusable = (*VirtualTable)(nil)
)

func TestBrailleCanvas_ZeroAndNegativeBounds(t *testing.T) {
	bcNeg := NewBrailleCanvas(-5, -3)
	if bcNeg.SubWidth() != 0 || bcNeg.SubHeight() != 0 {
		t.Fatalf("expected 0x0 subpixels for negative dimensions, got %dx%d", bcNeg.SubWidth(), bcNeg.SubHeight())
	}
	bcZero := NewBrailleCanvas(0, 0)
	bcZero.SetPixel(0, 0)
	buf := buffer.NewBuffer(5, 5)
	bcZero.Draw(buf, buf.Area())
}

func TestColorPicker_VisualWheelAndKeyFixes(t *testing.T) {
	cp := NewColorPickerModal()
	cp.OpenForColor("accent", "Accent 🎨", "#FF0000", nil)

	buf := buffer.NewBuffer(80, 24)
	cp.Render(buf, 80, 24, DefaultColorPickerTheme())

	// Wheel center is around startX+13, startY+8 -> (14+13=27, 2+8=10)
	startX := (80 - 52) / 2
	startY := (24 - 20) / 2
	wheelCell := buf.Cell(startX+13, startY+8)
	if wheelCell == nil || wheelCell.BgType == cell.ColorDefault {
		t.Fatalf("expected rendered color wheel cell at center, got %+v", wheelCell)
	}

	// Verify KeyRelease does not mutate saturation
	origSat := cp.Sat
	handled, _ := cp.HandleKey(input.Key{Type: input.KeyDown, Action: input.KeyRelease})
	if handled || cp.Sat != origSat {
		t.Fatal("expected KeyRelease to be ignored in ColorPickerModal")
	}

	// Verify KeyDown decreases saturation cleanly
	handled, _ = cp.HandleKey(input.Key{Type: input.KeyDown})
	if !handled || cp.Sat >= origSat {
		t.Fatalf("expected KeyDown to decrease saturation from %f, got %f", origSat, cp.Sat)
	}
}

func TestMarkdownRenderer_UTF8ScrollAndInlineStyles(t *testing.T) {
	raw := "# Заголовок\nПривет **жирный** *курсив* `код` 世界\n```go\nПривет()\n```"
	mr := NewMarkdownRenderer(raw)

	buf := buffer.NewBuffer(60, 10)
	// Negative scrollY must not panic
	mr.Render(buf, 0, 0, 60, 10, -5, DefaultMarkdownStyle())

	// Check Cyrillic line 1 rendered cleanly without gaps
	var row1 string
	var boldFound, italicFound, codeFound bool
	st := DefaultMarkdownStyle()
	for x := 0; x < 60; x++ {
		c := buf.Cell(x, 1)
		if c == nil {
			continue
		}
		if c.Rune != 0 {
			row1 += string(c.Rune)
		}
		if c.Modifier.Has(cell.AttrBold) {
			boldFound = true
		}
		if c.Modifier.Has(cell.AttrItalic) {
			italicFound = true
		}
		if c.Fg == st.CodeFg.Value && c.FgType == st.CodeFg.Type {
			codeFound = true
		}
	}
	if !strings.Contains(row1, "Привет") || !strings.Contains(row1, "жирный") || !strings.Contains(row1, "курсив") || !strings.Contains(row1, "код") {
		t.Fatalf("expected clean UTF-8 inline text, got %q", row1)
	}
	if !boldFound || !italicFound || !codeFound {
		t.Fatalf("expected bold=%v italic=%v code=%v to all be styled", boldFound, italicFound, codeFound)
	}
}

func TestDataGrid_RFC4180CSVAndCellWidths(t *testing.T) {
	cols := []DataGridColumn{
		{Name: "id", DataType: "int", IsPK: true},
		{Name: `col,"quoted"`, DataType: "text"},
	}
	rows := [][]string{
		{"1", "hello, \"world\"\nline2"},
		{"2", "🚀wide-emoji"},
	}
	dg := NewDataGridWidget("t", cols, rows)

	path := t.TempDir() + "/out.csv"
	if err := dg.ExportCSV(path); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read CSV failed: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(data))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("RFC 4180 CSV parse failed: %v\ncontent:\n%s", err, string(data))
	}
	if len(records) != 3 || records[1][1] != "hello, \"world\"\nline2" {
		t.Fatalf("unexpected parsed CSV records: %+v", records)
	}

	// Narrow render should not panic with wide emoji
	buf := buffer.NewBuffer(24, 6)
	dg.Render(buf, 0, 0, 24, 6, DefaultDataGridTheme())
}

func TestRadioAndCheckbox_SetItemsResetsBounds(t *testing.T) {
	rg := NewRadioGroup(RadioItem{ID: "a", Label: "Alpha"}, RadioItem{ID: "b", Label: "Beta"})
	buf := buffer.NewBuffer(40, 4)
	rg.Draw(buf, buffer.NewRect(0, 0, 40, 4))
	if len(rg.itemBounds) != 2 {
		t.Fatalf("expected 2 itemBounds, got %d", len(rg.itemBounds))
	}
	rg.SetItems([]RadioItem{{ID: "c", Label: "Gamma"}})
	if len(rg.itemBounds) != 0 {
		t.Fatalf("expected itemBounds reset after SetItems, got %d", len(rg.itemBounds))
	}

	cg := NewCheckboxGroup(CheckboxItem{ID: "1", Label: "One"}, CheckboxItem{ID: "2", Label: "Two"})
	cg.Draw(buf, buffer.NewRect(0, 0, 40, 4))
	if len(cg.itemBounds) != 2 {
		t.Fatalf("expected 2 checkbox itemBounds, got %d", len(cg.itemBounds))
	}
	cg.SetItems([]CheckboxItem{{ID: "3", Label: "Three"}})
	if len(cg.itemBounds) != 0 {
		t.Fatalf("expected checkbox itemBounds reset after SetItems, got %d", len(cg.itemBounds))
	}
}

func TestSelect_SingleOverlayRenderPass(t *testing.T) {
	sel := NewSelect("s", "Env", SelectItem{ID: "p", Label: "Prod"}, SelectItem{ID: "d", Label: "Dev"})
	sel.SetOpen(true)
	buf := buffer.NewBuffer(40, 10)
	sel.Draw(buf, buffer.NewRect(0, 0, 20, 1))

	// Before RenderOverlays, popup at Y=2 should NOT yet be drawn directly
	if c := buf.Cell(3, 2); c != nil && c.Rune == 'P' {
		t.Fatal("expected Select popup to defer drawing to overlay pass (avoid duplicate drawPopup)")
	}
	buf.RenderOverlays()
	var row string
	for x := 0; x < 20; x++ {
		if c := buf.Cell(x, 2); c != nil && c.Rune != 0 {
			row += string(c.Rune)
		}
	}
	if !strings.Contains(row, "Prod") {
		t.Fatalf("expected overlay pass to render 'Prod', got %q", row)
	}
}

func TestVirtualTable_NarrowClipHeaderAlignSortFilter(t *testing.T) {
	cols := []TableColumn{
		{Title: "ID", Width: 10, Align: AlignRight},
		{Title: "Name", Width: 15, Align: AlignLeft},
		{Title: "Status", Width: 10, Align: AlignCenter},
	}
	vt := NewTable(cols).
		SetHeaderAlign(0, AlignLeft).
		SetPadding(0).
		SetRows([][]string{
			{"2", "Bob", "IDLE"},
			{"1", "Alice", "ACTIVE"},
			{"3", "Charlie", "ACTIVE"},
		})

	// 1. Narrow buffer clipping: area width 14 in a 30-wide buffer must not bleed into x >= 14
	buf := buffer.NewBuffer(30, 8)
	vt.Draw(buf, buffer.NewRect(0, 0, 14, 8))
	for y := 0; y < 8; y++ {
		for x := 14; x < 30; x++ {
			c := buf.Cell(x, y)
			if c != nil && c.Rune != 0 && c.Rune != ' ' {
				t.Fatalf("horizontal column bleed at (%d,%d): %q", x, y, c.Rune)
			}
		}
	}

	// 2. Verify SetHeaderAlign(0, AlignLeft) keeps "ID" at left edge (x=0) even though col.Align == AlignRight
	bufWide := buffer.NewBuffer(40, 8)
	vt.Draw(bufWide, buffer.NewRect(0, 0, 40, 8))
	if c := bufWide.Cell(0, 0); c == nil || c.Rune != 'I' {
		t.Fatalf("expected left-aligned header 'I' at (0,0), got %+v", c)
	}

	// 3. SortBy
	vt.SortBy(1, true)
	if vt.staticRows[0][1] != "Alice" || vt.staticRows[2][1] != "Charlie" {
		t.Fatalf("unexpected ascending sort order: %+v", vt.staticRows)
	}
	vt.SortBy(1, false)
	if vt.staticRows[0][1] != "Charlie" {
		t.Fatalf("unexpected descending sort order: %+v", vt.staticRows)
	}

	// 4. Filter & clear
	vt.Filter("active")
	if vt.TotalRows() != 2 {
		t.Fatalf("expected 2 filtered rows, got %d", vt.TotalRows())
	}
	vt.Filter("")
	if vt.TotalRows() != 3 {
		t.Fatalf("expected 3 restored rows after clearing filter, got %d", vt.TotalRows())
	}
}

func TestTextInput_CombiningMarkCursorSync(t *testing.T) {
	ti := NewTextInput().SetPrompt("> ")
	ti.SetValue("e\u0301a") // 'e' + combining acute (width 0) + 'a'
	ti.SetCursor(2)        // pointing at 'a'

	buf := buffer.NewBuffer(20, 1)
	ti.Draw(buf, buffer.NewRect(0, 0, 20, 1))

	// Prompt "> " takes cols 0,1; 'e' is at col 2; combining mark is width 0; 'a' is at col 3!
	c := buf.Cell(3, 0)
	if c == nil || c.Rune != 'a' || !c.Modifier.Has(cell.AttrReverse) {
		t.Fatalf("expected cursor on 'a' at col 3 (no combining mark desync), got %+v", c)
	}

	// Clicking at col 3 (relX=1) should place cursor at index 2 ('a')
	ti.HandleMouse(tea.MouseMsg{Mouse: input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		X:      3,
		Y:      0,
	}}, buffer.NewRect(0, 0, 20, 1))
	if ti.Cursor() != 2 {
		t.Fatalf("expected cursor 2 after click on 'a', got %d", ti.Cursor())
	}
}

func TestInteractiveWidgets_IgnoreReleaseAndSuper(t *testing.T) {
	// Button
	clicked := false
	btn := NewButton("b", "Go", func() { clicked = true }).SetHotkey('g')
	btn.Focus()
	if btn.HandleKey(input.Key{Type: input.KeyEnter, Action: input.KeyRelease}) || clicked {
		t.Fatal("Button should ignore KeyRelease")
	}
	if btn.HandleKey(input.Key{Type: input.KeyRune, Rune: 'g', Mod: input.ModSuper}) || clicked {
		t.Fatal("Button should ignore Super+hotkey")
	}

	// Checkbox
	cb := NewCheckbox("c", "Chk", false)
	cb.Focus()
	if cb.HandleKey(input.Key{Type: input.KeySpace, Action: input.KeyRelease}) || cb.IsChecked() {
		t.Fatal("Checkbox should ignore KeyRelease")
	}

	// RadioButton
	rb := NewRadioButton("r", "Rad", false)
	rb.Focus()
	if rb.HandleKey(input.Key{Type: input.KeySpace, Action: input.KeyRelease}) || rb.IsSelected() {
		t.Fatal("RadioButton should ignore KeyRelease")
	}

	// Tabs
	tabs := NewTabs(TabItem{ID: "1", Title: "One", Hotkey: '1'}, TabItem{ID: "2", Title: "Two", Hotkey: '2'})
	if tabs.HandleKey(input.Key{Type: input.KeyRight, Action: input.KeyRelease}) || tabs.Active() != 0 {
		t.Fatal("Tabs should ignore KeyRelease")
	}
	if tabs.HandleKey(input.Key{Type: input.KeyRune, Rune: '2', Mod: input.ModSuper}) || tabs.Active() != 0 {
		t.Fatal("Tabs should ignore Super+hotkey")
	}

	// VirtualList & VirtualTable
	vl := NewVirtualList(10, nil)
	if vl.HandleKey(input.Key{Type: input.KeyDown, Action: input.KeyRelease}, 5) || vl.Selected() != 0 {
		t.Fatal("VirtualList should ignore KeyRelease")
	}
	if vl.HandleKey(input.Key{Type: input.KeyRune, Rune: 'j', Mod: input.ModSuper}, 5) || vl.Selected() != 0 {
		t.Fatal("VirtualList should ignore Super+'j'")
	}

	vt := NewTable([]TableColumn{{Title: "A"}}).SetTotalRows(10)
	if vt.HandleKey(input.Key{Type: input.KeyDown, Action: input.KeyRelease}, 5) || vt.Selected() != 0 {
		t.Fatal("VirtualTable should ignore KeyRelease")
	}
	if vt.HandleKey(input.Key{Type: input.KeyRune, Rune: 'j', Mod: input.ModSuper}, 5) || vt.Selected() != 0 {
		t.Fatal("VirtualTable should ignore Super+'j'")
	}

	// TextInput
	ti := NewTextInput()
	if ti.HandleKey(input.Key{Type: input.KeyRune, Rune: 'x', Action: input.KeyRelease}) || ti.Value() != "" {
		t.Fatal("TextInput should ignore KeyRelease")
	}
	if ti.HandleKey(input.Key{Type: input.KeyRune, Rune: 'x', Mod: input.ModSuper}) || ti.Value() != "" {
		t.Fatal("TextInput should ignore Super+'x'")
	}
}
