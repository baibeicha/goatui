package goatui

import (
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/router"
	"github.com/baibeicha/goatui/pkg/tea"
	"github.com/baibeicha/goatui/pkg/ui"
	"github.com/baibeicha/goatui/pkg/window"
)

func TestApp_TabsAndNavigation(t *testing.T) {
	app := NewApp("TestApp")

	rendered1 := false
	rendered2 := false

	app.AddTab("t1", "Tab One", func(f *tea.Frame, area buffer.Rect) {
		rendered1 = true
	})
	app.AddTab("t2", "Tab Two", func(f *tea.Frame, area buffer.Rect) {
		rendered2 = true
	})

	if app.ActiveTab() != "t1" {
		t.Fatalf("expected initial active tab 't1', got '%s'", app.ActiveTab())
	}

	buf := buffer.NewBuffer(80, 24)
	frame := &tea.Frame{Buffer: buf}
	app.View(frame)

	if !rendered1 {
		t.Fatal("expected tab 1 to be rendered")
	}

	// Switch tab by ID
	app.SetActiveTab("t2")
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected active tab 't2', got '%s'", app.ActiveTab())
	}
	app.View(frame)
	if !rendered2 {
		t.Fatal("expected tab 2 to be rendered after switch")
	}
}

func TestApp_ModalsAndToasts(t *testing.T) {
	app := NewApp("TestApp")

	// Toast
	app.ToastInfo("Info", "Test message")
	if app.toasts.Count() != 1 {
		t.Fatalf("expected 1 toast, got %d", app.toasts.Count())
	}

	// Alert Modal
	dismissed := false
	app.Alert("Alert Title", "Alert Message", func() {
		dismissed = true
	})

	if app.modal == nil {
		t.Fatal("expected modal to be active")
	}

	// Dismiss via Enter
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	if !dismissed {
		t.Fatal("expected alert onDismiss to be called")
	}

	// Confirm Modal
	confirmed := false
	cancelled := false
	app.Confirm("Confirm Title", "Confirm Message", func() {
		confirmed = true
	}, func() {
		cancelled = true
	})

	// Press Tab to switch to Cancel, then Enter
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	if !cancelled {
		t.Fatal("expected confirm cancel to be called")
	}
	_ = confirmed
}

func TestApp_HotkeysAndMouse(t *testing.T) {
	app := NewApp("TestApp")

	triggered := false
	app.OnKeyRune('d', func() {
		triggered = true
	})

	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'd'}})
	if !triggered {
		t.Fatal("expected hotkey 'd' to trigger")
	}

	// Mouse click on Tab 2
	app.AddTab("a", "Alpha", nil)
	app.AddTab("b", "Beta", nil)

	buf := buffer.NewBuffer(80, 24)
	frame := &tea.Frame{Buffer: buf}
	app.View(frame)

	// Tab bounds were recorded
	if len(app.tabBounds) < 2 {
		t.Fatalf("expected at least 2 tab bounds, got %d", len(app.tabBounds))
	}

	target := app.tabBounds[1]
	app.Update(tea.MouseMsg{Mouse: input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		X:      target.X + 1,
		Y:      target.Y,
	}})

	if app.ActiveTab() != "b" {
		t.Fatalf("expected tab 'b' to become active after mouse click, got %s", app.ActiveTab())
	}

	// Test Tab-specific Key and Mouse routing
	tabKeyHandled := false
	tabMouseHandled := false
	app.SetTabOnKey("b", func(key input.Key) bool {
		tabKeyHandled = true
		return true
	})
	app.SetTabOnMouse("b", func(msg tea.MouseMsg) bool {
		tabMouseHandled = true
		return true
	})

	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	if !tabKeyHandled {
		t.Fatal("expected tab 'b' key handler to be called")
	}

	app.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: 50, Y: 10}})
	if !tabMouseHandled {
		t.Fatal("expected tab 'b' mouse handler to be called")
	}

	// Test Default Ctrl+Q quit
	_, quitCmd := app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'q', Mod: input.ModCtrl}})
	if quitCmd == nil {
		t.Fatal("expected quit command on Ctrl+Q")
	}

	// Test small screen rendering (area.Height < 3)
	smallBuf := buffer.NewBuffer(40, 2)
	smallFrame := &tea.Frame{Buffer: smallBuf}
	app.View(smallFrame) // Should render without panic
}

func TestApp_TabCyclingAndNumericKeys(t *testing.T) {
	app := NewApp("NavigationTest")
	app.AddTab("t1", "First", nil)
	app.AddTab("t2", "Second", nil)
	app.AddTab("t3", "Third", nil)

	if app.ActiveTab() != "t1" {
		t.Fatalf("expected initial tab t1, got %s", app.ActiveTab())
	}

	// 1. Plain Tab cycles forward
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected tab t2 after Tab, got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t3" {
		t.Fatalf("expected tab t3 after second Tab, got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t1" {
		t.Fatalf("expected tab t1 wrap around after third Tab, got %s", app.ActiveTab())
	}

	// 2. Shift+Tab and Backtab cycle backward
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab, Mod: input.ModShift}})
	if app.ActiveTab() != "t3" {
		t.Fatalf("expected tab t3 after Shift+Tab, got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyBacktab}})
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected tab t2 after Backtab, got %s", app.ActiveTab())
	}

	// 3. Digits '1'..'9' jump directly to tabs
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '1'}})
	if app.ActiveTab() != "t1" {
		t.Fatalf("expected tab t1 after key '1', got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '3'}})
	if app.ActiveTab() != "t3" {
		t.Fatalf("expected tab t3 after key '3', got %s", app.ActiveTab())
	}

	// Out of range digit should not change tab
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '9'}})
	if app.ActiveTab() != "t3" {
		t.Fatalf("expected tab t3 unchanged after key '9', got %s", app.ActiveTab())
	}

	// 4. Alt+1..9 navigation
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2', Mod: input.ModAlt}})
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected tab t2 after Alt+2, got %s", app.ActiveTab())
	}

	// 5. Active tab with SetTabInterceptTab(true) can consume Tab
	consumed := false
	app.SetTabInterceptTab("t2", true)
	app.SetTabOnKey("t2", func(key input.Key) bool {
		if key.Type == input.KeyTab {
			consumed = true
			return true
		}
		return false
	})
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if !consumed {
		t.Fatal("expected active tab key handler to consume Tab")
	}
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected active tab to remain t2 when Tab consumed, got %s", app.ActiveTab())
	}

	// 6. Active tab without SetTabInterceptTab cannot intercept Tab
	app.SetTabInterceptTab("t2", false)
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t3" {
		t.Fatalf("expected Tab to switch to t3 when interceptTab is false, got %s", app.ActiveTab())
	}
}

func TestApp_HelpDialog(t *testing.T) {
	app := NewApp("HelpTest")
	app.AddTab("main", "Main", nil)
	app.SetKeyHints(
		ui.KeyHint{Key: "Tab", Desc: "Switch Tab"},
		ui.KeyHint{Key: "F", Desc: "Flatten"},
	)

	// Press '?' to toggle help
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '?'}})
	if app.modal == nil || !app.isHelpOpen {
		t.Fatal("expected help modal to be open after pressing '?'")
	}

	// Press '?' again to toggle off
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '?'}})
	if app.modal != nil || app.isHelpOpen {
		t.Fatal("expected help modal to close after pressing '?' again")
	}

	// F1 opens help
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyF1}})
	if app.modal == nil || !app.isHelpOpen {
		t.Fatal("expected help modal open after F1")
	}

	// 'q' closes help
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'q'}})
	if app.modal != nil || app.isHelpOpen {
		t.Fatal("expected help modal closed after 'q'")
	}
}

func TestApp_KittyKeyboardProtocol(t *testing.T) {
	app := NewApp("KittyApp")
	app.AddTab("tab1", "Tab 1", nil)
	app.AddTab("tab2", "Tab 2", nil)
	app.AddTab("tab3", "Tab 3", nil)

	if app.HasKittyKeyboard() {
		t.Fatal("expected HasKittyKeyboard to be false initially")
	}

	// Update with KittyModeMsg
	app.Update(tea.KittyModeMsg{Flags: 7})
	if !app.HasKittyKeyboard() || app.KittyFlags() != 7 {
		t.Fatalf("expected HasKittyKeyboard=true and KittyFlags=7, got %v, %d", app.HasKittyKeyboard(), app.KittyFlags())
	}

	// Test Ctrl+Tab tab cycling (which is unique to Kitty keyboard protocol)
	if app.ActiveTab() != "tab1" {
		t.Fatalf("expected active tab 'tab1', got %s", app.ActiveTab())
	}

	// Send Ctrl+Tab (KeyTab with ModCtrl)
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab, Mod: input.ModCtrl, Action: input.KeyPress}})
	if app.ActiveTab() != "tab2" {
		t.Fatalf("expected active tab 'tab2' after Ctrl+Tab, got %s", app.ActiveTab())
	}

	// Verify KeyRelease for Ctrl+Tab does NOT cycle tabs again
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab, Mod: input.ModCtrl, Action: input.KeyRelease}})
	if app.ActiveTab() != "tab2" {
		t.Fatalf("expected active tab to remain 'tab2' on KeyRelease, got %s", app.ActiveTab())
	}

	// Send Ctrl+Shift+Tab (KeyBacktab with ModCtrl and ModShift)
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyBacktab, Mod: input.ModCtrl | input.ModShift, Action: input.KeyPress}})
	if app.ActiveTab() != "tab1" {
		t.Fatalf("expected active tab 'tab1' after Ctrl+Shift+Tab, got %s", app.ActiveTab())
	}

	// Verify hotkeys do not execute on KeyRelease
	hotkeyCount := 0
	app.OnKeyRune('z', func() { hotkeyCount++ })
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'z', Action: input.KeyPress}})
	if hotkeyCount != 1 {
		t.Fatalf("expected hotkey to fire on KeyPress, count=%d", hotkeyCount)
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'z', Action: input.KeyRelease}})
	if hotkeyCount != 1 {
		t.Fatalf("expected hotkey count to remain 1 on KeyRelease, got %d", hotkeyCount)
	}

	// Verify Help dialog toggle does not re-toggle on KeyRelease
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '?', Action: input.KeyPress}})
	if !app.isHelpOpen {
		t.Fatalf("expected help dialog open after '?' KeyPress")
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '?', Action: input.KeyRelease}})
	if !app.isHelpOpen {
		t.Fatalf("expected help dialog to remain open after '?' KeyRelease")
	}
	app.CloseModal()

	// Test configuration options
	app.WithKittyKeyboard(KittyModeDisambiguateEscapeCodes | KittyModeReportEventTypes)
	if !app.kittyExplicit || app.kittyDisabled || app.kittyFlags != 3 {
		t.Fatalf("WithKittyKeyboard option failed")
	}

	app.WithoutKittyKeyboard()
	if !app.kittyExplicit || !app.kittyDisabled {
		t.Fatalf("WithoutKittyKeyboard option failed")
	}
}

type testLifecycleScreen struct {
	window.BaseScreen
	id           string
	mounted      int
	paused       int
	resumed      int
	inited       int
	keys         []input.Key
	customMsgs   []tea.Msg
	consumesKeys bool
	drawOutOfBox bool
}

type testCustomMsg struct{ value string }
type testInitMsg struct{}

func (s *testLifecycleScreen) Init() tea.Cmd {
	s.inited++
	return func() tea.Msg { return testInitMsg{} }
}

func (s *testLifecycleScreen) OnMount(ctx *router.RouteContext) { s.mounted++ }
func (s *testLifecycleScreen) OnPause()                         { s.paused++ }
func (s *testLifecycleScreen) OnResume()                        { s.resumed++ }

func (s *testLifecycleScreen) ConsumesKey(k input.Key) bool {
	return s.consumesKeys
}

func (s *testLifecycleScreen) Update(msg tea.Msg) (window.Screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyMsg:
		s.keys = append(s.keys, m.Key)
	default:
		s.customMsgs = append(s.customMsgs, m)
	}
	return s, nil
}

func (s *testLifecycleScreen) View(f *tea.Frame) {
	// Draw inside bodyArea using absolute coords (e.g. (2, 4))
	f.Buffer.SetString(2, 4, "BODY", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	if s.drawOutOfBox {
		// Attempt to overwrite header (Y=0) and footer (Y=9)
		f.Buffer.SetString(0, 0, "XXXX", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
		f.Buffer.SetString(0, 9, "YYYY", cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
	}
}

func TestApp_ScreenBodyClipAndFooterNoOverlap(t *testing.T) {
	app := NewApp("ClipApp")
	scr := &testLifecycleScreen{id: "s1", drawOutOfBox: true}
	app.AddTabScreen("s1", "One", scr)
	app.SetStatus("VeryLongStatusMessageThatShouldTruncateCleanly", "Right")
	app.SetKeyHints(
		ui.KeyHint{Key: "Tab", Desc: "Next"},
		ui.KeyHint{Key: "q", Desc: "Quit"},
	)

	// 30x10 terminal: header=0, divider=1, body=2..8, footer=9
	buf := buffer.NewBuffer(30, 10)
	outerClip := buffer.NewRect(0, 0, 30, 10)
	buf.SetClip(outerClip)
	f := &tea.Frame{Buffer: buf}

	app.View(f)

	// Header at (0, 0) must NOT be overwritten by "XXXX"
	if c := buf.Cell(1, 0); c == nil || c.Rune == 'X' {
		t.Fatalf("expected header Y=0 to be protected by bodyArea clip, got %+v", c)
	}
	// Body absolute coordinate (2, 4) MUST be drawn
	if c := buf.Cell(2, 4); c == nil || c.Rune != 'B' {
		t.Fatalf("expected 'B' at absolute (2, 4) inside bodyArea, got %+v", c)
	}
	// Footer at (0, 9) must NOT be overwritten by "YYYY"
	if c := buf.Cell(0, 9); c == nil || c.Rune == 'Y' {
		t.Fatalf("expected footer Y=9 to be protected by bodyArea clip, got %+v", c)
	}
	// Prior clip must be restored
	if restored := buf.ClipRect(); restored == nil || *restored != outerClip {
		t.Fatalf("expected outer clip %+v restored, got %v", outerClip, restored)
	}

	// Verify footer row 9 contains truncated statusLeft with ellipsis and does not overlap khArea
	var footerRunes strings.Builder
	for x := 0; x < 30; x++ {
		if c := buf.Cell(x, 9); c != nil && c.Rune != 0 {
			footerRunes.WriteRune(c.Rune)
		} else {
			footerRunes.WriteRune(' ')
		}
	}
	footerStr := footerRunes.String()
	if !strings.Contains(footerStr, "…") {
		t.Fatalf("expected truncated statusLeft with ellipsis on narrow footer, got %q", footerStr)
	}
}

func TestApp_ConsumesKeyVsGlobalNavigation(t *testing.T) {
	// 1. External screen without ConsumesKey (consumesKeys=false) allows '1'..'9', Tab, 'q', Ctrl+Q
	app := NewApp("ConsumesTest")
	s1 := &testLifecycleScreen{id: "t1", consumesKeys: false}
	s2 := &testLifecycleScreen{id: "t2", consumesKeys: false}
	app.AddTabScreen("t1", "Tab1", s1)
	app.AddTabScreen("t2", "Tab2", s2)

	qTriggered := false
	app.OnKeyRune('q', func() { qTriggered = true })

	// '2' switches to tab 2
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2'}})
	if app.ActiveTab() != "t2" {
		t.Fatalf("expected '2' to switch to t2 when screen does not consume keys, got %s", app.ActiveTab())
	}

	// Tab switches back to t1
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t1" {
		t.Fatalf("expected Tab to switch to t1, got %s", app.ActiveTab())
	}

	// 'q' triggers global hotkey
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'q'}})
	if !qTriggered {
		t.Fatal("expected 'q' hotkey to trigger when screen does not consume keys")
	}

	// 2. Screen WITH ConsumesKey returning true suppresses '2', Tab, 'q', and Ctrl+Q
	s1.consumesKeys = true
	qTriggered = false
	s1.keys = nil

	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2'}})
	if app.ActiveTab() != "t1" {
		t.Fatalf("expected '2' suppressed when ConsumesKey returns true, got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if app.ActiveTab() != "t1" {
		t.Fatalf("expected Tab suppressed when ConsumesKey returns true, got %s", app.ActiveTab())
	}
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'q'}})
	if qTriggered {
		t.Fatal("expected 'q' hotkey suppressed when ConsumesKey returns true")
	}
	_, quitCmd := app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'q', Mod: input.ModCtrl}})
	if quitCmd != nil {
		t.Fatal("expected Ctrl+Q suppressed when ConsumesKey returns true")
	}
	if len(s1.keys) != 4 {
		t.Fatalf("expected all 4 consumed keys delivered to s1, got %d", len(s1.keys))
	}
}

func TestApp_ScreenLifecycleAndAutoOptOut(t *testing.T) {
	// 1. Default autoScreenLifecycle=true
	app := NewApp("LifecycleOn")
	s1 := &testLifecycleScreen{id: "t1"}
	s2 := &testLifecycleScreen{id: "t2"}
	app.AddTabScreen("t1", "One", s1)
	app.AddTabScreen("t2", "Two", s2)

	initCmd := app.Init()
	if initCmd == nil {
		t.Fatal("expected non-nil Init cmd")
	}
	if s1.mounted != 1 || s1.inited != 1 {
		t.Fatalf("expected s1 mounted=1, inited=1 after Init, got mounted=%d inited=%d", s1.mounted, s1.inited)
	}
	if s2.mounted != 0 || s2.inited != 0 {
		t.Fatalf("expected inactive s2 not yet mounted, got mounted=%d inited=%d", s2.mounted, s2.inited)
	}

	// Non-Key/Mouse message forwarded to active screen
	app.Update(testCustomMsg{value: "hello"})
	if len(s1.customMsgs) != 1 {
		t.Fatalf("expected non-Key/Mouse message forwarded to s1, got %d", len(s1.customMsgs))
	}

	// Switch to tab 2: pauses s1, mounts & inits s2
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2'}})
	if s1.paused != 1 {
		t.Fatalf("expected s1 paused=1 on switch to t2, got %d", s1.paused)
	}
	if s2.mounted != 1 || s2.inited != 1 {
		t.Fatalf("expected s2 mounted=1, inited=1 on switch to t2, got mounted=%d inited=%d", s2.mounted, s2.inited)
	}

	// Switch back to tab 1: pauses s2, resumes s1 (without re-mounting/re-initing)
	app.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '1'}})
	if s2.paused != 1 || s1.resumed != 1 || s1.mounted != 1 || s1.inited != 1 {
		t.Fatalf("expected s2.paused=1 s1.resumed=1 s1.mounted=1 s1.inited=1, got %d %d %d %d",
			s2.paused, s1.resumed, s1.mounted, s1.inited)
	}

	// 2. Opt-out via SetAutoScreenLifecycle(false)
	app2 := NewApp("LifecycleOff").SetAutoScreenLifecycle(false)
	o1 := &testLifecycleScreen{id: "o1"}
	o2 := &testLifecycleScreen{id: "o2"}
	app2.AddTabScreen("o1", "One", o1)
	app2.AddTabScreen("o2", "Two", o2)
	app2.Init()
	app2.Update(testCustomMsg{value: "ignored"})
	app2.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2'}})

	if o1.mounted != 0 || o1.inited != 0 || o1.paused != 0 || len(o1.customMsgs) != 0 {
		t.Fatalf("expected no auto lifecycle/custom msg forwarding for o1 when disabled, got %+v", o1)
	}
	if o2.mounted != 0 || o2.inited != 0 {
		t.Fatalf("expected no auto lifecycle for o2 when disabled, got %+v", o2)
	}
}


