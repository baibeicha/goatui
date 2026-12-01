package goatui_test

import (
	"testing"
	"time"

	"github.com/baibeicha/goatui"
)

func TestGoatUIExports(t *testing.T) {
	// Widgets
	tabs := goatui.NewTabs(
		goatui.TabItem{ID: "1", Title: "Tab 1", Hotkey: '1'},
		goatui.TabItem{ID: "2", Title: "Tab 2", Hotkey: '2'},
	)
	if tabs == nil {
		t.Fatal("expected tabs != nil")
	}

	tree := goatui.NewTreeView(
		&goatui.TreeNode{ID: "root", Label: "Root"},
	)
	if tree == nil {
		t.Fatal("expected tree != nil")
	}

	// Modal
	modal := goatui.NewInputModal("Title", "Prompt:", "Default", nil, nil)
	if modal == nil {
		t.Fatal("expected modal != nil")
	}

	// Replace Cmd
	replaceCmd := goatui.NavigateReplace("/test")
	msg := replaceCmd()
	repMsg, ok := msg.(goatui.NavigateReplaceMsg)
	if !ok || repMsg.URL != "/test" {
		t.Fatalf("unexpected replace msg: %v", msg)
	}

	// Animation
	c1 := goatui.NewAnimationController(100*time.Millisecond, goatui.Linear)
	c2 := goatui.NewAnimationController(100*time.Millisecond, goatui.EaseInOutQuad)
	seq := goatui.NewSequenceController(c1, c2)
	if seq == nil {
		t.Fatal("expected seq != nil")
	}
	par := goatui.NewParallelController(c1, c2)
	if par == nil {
		t.Fatal("expected par != nil")
	}

	ps := goatui.NewParticleSystem(goatui.NewRect(0, 0, 80, 24), 9.8)
	if ps == nil {
		t.Fatal("expected ps != nil")
	}
	ps.EmitConfetti(10, 40, 12)
	ps.EmitSparks(10, 40, 12)
	ps.Update(0.016)

	// Sixel
	enc := goatui.NewSixelEncoder()
	if enc == nil {
		t.Fatal("expected sixel encoder != nil")
	}

	// Newly exported widgets & constructors
	vl := goatui.NewVirtualList(10, goatui.DefaultTextRenderer([]string{"a", "b"}, goatui.DefaultColor(), goatui.DefaultColor()))
	if vl == nil || vl.TotalItems() != 10 {
		t.Fatalf("expected vl.TotalItems() == 10, got %v", vl)
	}

	ti := goatui.NewTextInput().SetPasswordMode(true)
	if ti == nil || ti.EchoMode() != goatui.EchoPassword {
		t.Fatal("expected TextInput with EchoPassword")
	}

	gauge := goatui.NewGauge().SetPercent(0.75)
	if gauge == nil {
		t.Fatal("expected gauge != nil")
	}

	spark := goatui.NewSparkline([]float64{1, 2, 3})
	if spark == nil {
		t.Fatal("expected spark != nil")
	}

	bc := goatui.NewBrailleCanvas(20, 10)
	if bc == nil || bc.SubWidth() != 40 {
		t.Fatal("expected braille canvas subwidth 40")
	}

	pwModal := goatui.NewPasswordModal("Auth", "Enter pass:", nil, nil)
	if pwModal == nil {
		t.Fatal("expected pwModal != nil")
	}

	// Built-in Themes
	if goatui.CyberpunkTheme.Name != "Cyberpunk" {
		t.Errorf("expected CyberpunkTheme, got %s", goatui.CyberpunkTheme.Name)
	}
	if goatui.MatrixTheme.Name != "Matrix" {
		t.Errorf("expected MatrixTheme, got %s", goatui.MatrixTheme.Name)
	}
	if goatui.ForestTheme.Name != "Forest" {
		t.Errorf("expected ForestTheme, got %s", goatui.ForestTheme.Name)
	}

	// Message types & Modifiers
	_ = goatui.PasteMsg{Text: "pasted"}
	_ = goatui.FocusMsg{}
	_ = goatui.BlurMsg{}
	if goatui.ModCtrl == 0 || goatui.ModAlt == 0 || goatui.ModShift == 0 {
		t.Errorf("expected non-zero modifier constants")
	}
}

func TestGoatUINewFacadeExports(t *testing.T) {
	// SynodicDarkTheme
	if goatui.SynodicDarkTheme.Name != "Synodic Dark" {
		t.Errorf("expected Synodic Dark theme, got %q", goatui.SynodicDarkTheme.Name)
	}

	// Terminal & VTerm exports
	vt := goatui.NewVTerm(80, 24)
	if vt == nil {
		t.Fatal("expected VTerm != nil")
	}
	var _ *goatui.VTerm = vt
	var _ goatui.PTYSession
	_ = goatui.StartShell
	if seq := goatui.KeyToVT(goatui.Key{Type: goatui.KeyEnter}); len(seq) == 0 {
		t.Fatal("expected KeyToVT(KeyEnter) to return non-empty sequence")
	}
	tw := goatui.NewTerminalWidget(80, 24)
	if tw == nil {
		t.Fatal("expected TerminalWidget != nil")
	}
	var _ *goatui.TerminalWidget = tw

	// MarkdownRenderer
	mdStyle := goatui.DefaultMarkdownStyle()
	var _ goatui.MarkdownStyle = mdStyle
	mr := goatui.NewMarkdownRenderer("# Hello\nWorld")
	if mr == nil || len(mr.Lines) == 0 {
		t.Fatal("expected MarkdownRenderer with parsed lines")
	}
	var _ *goatui.MarkdownRenderer = mr

	// DataGridWidget
	dgTheme := goatui.DefaultDataGridTheme()
	var _ goatui.DataGridTheme = dgTheme
	cols := []goatui.DataGridColumn{{Name: "id", DataType: "int", IsPK: true}}
	dg := goatui.NewDataGridWidget("users", cols, [][]string{{"1"}})
	if dg == nil || len(dg.Columns) != 1 {
		t.Fatal("expected DataGridWidget with 1 column")
	}
	var _ *goatui.DataGridWidget = dg

	// ColorPickerModal
	cpTheme := goatui.DefaultColorPickerTheme()
	var _ goatui.ColorPickerTheme = cpTheme
	cp := goatui.NewColorPickerModal()
	if cp == nil {
		t.Fatal("expected ColorPickerModal != nil")
	}
	var _ *goatui.ColorPickerModal = cp

	// Media renderers & encoders
	hb := goatui.NewHalfBlockRenderer()
	if hb == nil {
		t.Fatal("expected HalfBlockRenderer != nil")
	}
	var _ *goatui.HalfBlockRenderer = hb

	ke := goatui.NewKittyEncoder()
	if ke == nil {
		t.Fatal("expected KittyEncoder != nil")
	}
	var _ *goatui.KittyEncoder = ke

	ie := goatui.NewITerm2Encoder()
	if ie == nil {
		t.Fatal("expected ITerm2Encoder != nil")
	}
	var _ *goatui.ITerm2Encoder = ie

	// Declarative UI types & ScrollView
	var box *goatui.Container = goatui.VBox()
	if box == nil {
		t.Fatal("expected VBox Container != nil")
	}
	var _ goatui.View = box
	var _ *goatui.DividerView
	var _ *goatui.ButtonView
	sv := goatui.NewScrollView(box)
	if sv == nil {
		t.Fatal("expected ScrollView != nil")
	}
	var _ *goatui.ScrollView = sv

	// TextArea, FocusManager, Focusable, WithFPS
	ta := goatui.NewTextArea()
	if ta == nil {
		t.Fatal("expected TextArea != nil")
	}
	var _ *goatui.TextArea = ta
	var focusable goatui.Focusable = ta
	fm := goatui.NewFocusManager(focusable)
	if fm == nil || fm.Focused() == nil {
		t.Fatal("expected FocusManager with active focus")
	}
	var _ *goatui.FocusManager = fm
	if opt := goatui.WithFPS(60); opt == nil {
		t.Fatal("expected WithFPS option != nil")
	}

	// Layout constraints & Validation
	cMin := goatui.FlexMin(10)
	cBounded := goatui.FlexBounded(5, 20, 2)
	if cMin.Val != 10 || cBounded.Val2 != 20 {
		t.Fatalf("unexpected FlexMin/FlexBounded values: %+v %+v", cMin, cBounded)
	}
	rule, err := goatui.TryRegex(`^[a-z]+$`, "lowercase only")
	if err != nil || rule == nil {
		t.Fatalf("expected valid TryRegex rule, got err=%v", err)
	}
	if _, badErr := goatui.TryRegex(`[unclosed`, "bad"); badErr == nil {
		t.Fatal("expected error for invalid regex")
	}

	// ScreenHarness
	sh := goatui.NewScreenHarness(40, 10)
	if sh == nil {
		t.Fatal("expected ScreenHarness != nil")
	}
	var _ *goatui.ScreenHarness = sh
	sh.Feed([]byte("hello goatui"))
	if !sh.Contains("hello goatui") {
		t.Fatal("expected ScreenHarness to contain fed text")
	}
}
