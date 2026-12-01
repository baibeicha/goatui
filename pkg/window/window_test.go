package window

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/router"
	"github.com/baibeicha/goatui/pkg/tea"
)

type mockScreen struct {
	BaseScreen
	name      string
	mounted   bool
	paused    bool
	resumed   bool
	destroyed bool
}

func (m *mockScreen) OnMount(ctx *router.RouteContext) { m.mounted = true }
func (m *mockScreen) OnPause()                         { m.paused = true }
func (m *mockScreen) OnResume()                        { m.resumed = true }
func (m *mockScreen) OnDestroy()                       { m.destroyed = true }

func (m *mockScreen) View(f *tea.Frame) {
	f.Buffer.SetString(0, 0, m.name, cell.DefaultColor(), cell.DefaultColor(), cell.AttrNone)
}

func TestWindowManagerLifecycle(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)

	s1 := &mockScreen{name: "Screen1"}
	s2 := &mockScreen{name: "Screen2"}

	// Push Screen 1
	wm.Push(s1, router.NewRouteContext("/s1", r.Session()))
	if !s1.mounted {
		t.Errorf("Screen 1 should be mounted")
	}
	if wm.ActiveScreen() != s1 {
		t.Errorf("Screen 1 should be active")
	}

	// Push Screen 2 -> Screen 1 should be paused
	wm.Push(s2, router.NewRouteContext("/s2", r.Session()))
	if !s1.paused {
		t.Errorf("Screen 1 should be paused when Screen 2 is pushed")
	}
	if !s2.mounted {
		t.Errorf("Screen 2 should be mounted")
	}
	if wm.ActiveScreen() != s2 {
		t.Errorf("Screen 2 should be active")
	}

	// Pop Screen 2 -> Screen 2 should be destroyed, Screen 1 resumed
	wm.Pop()
	if !s2.destroyed {
		t.Errorf("Screen 2 should be destroyed on Pop")
	}
	if !s1.resumed {
		t.Errorf("Screen 1 should be resumed on Pop")
	}
	if wm.ActiveScreen() != s1 {
		t.Errorf("Screen 1 should be active after Pop")
	}

	// Popping Screen 1 (root) should not remove it
	wm.Pop()
	if wm.ActiveScreen() != s1 {
		t.Errorf("Root screen should not be popped")
	}
}

func TestWindowManagerModal(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)

	s := &mockScreen{name: "MainScreen"}
	wm.Push(s, router.NewRouteContext("/", r.Session()))

	alertDismissed := false
	alert := AlertModal("Alert", "Something happened", func() tea.Cmd {
		alertDismissed = true
		return nil
	})

	// Open Modal
	wm.Update(ShowModalMsg{Modal: alert})

	// Render frame and verify backdrop dimming
	buf := buffer.NewBuffer(60, 20)
	f := &tea.Frame{Buffer: buf}
	wm.View(f)

	// Focus trap: send Enter to modal
	wm.Update(tea.KeyMsg{Key: input.Key{Type: 1}}) // Enter
	if !alertDismissed {
		t.Errorf("Alert should be dismissed by Enter key")
	}
}

func TestOmnibarFiltering(t *testing.T) {
	ob := NewOmnibar()
	ob.AddRoute("/dashboard", "Main Overview")
	ob.AddRoute("/users", "User directory")
	ob.AddRoute("/users/:id", "User profile")
	ob.Open()

	if len(ob.filtered) != 3 {
		t.Errorf("Expected 3 items, got %d", len(ob.filtered))
	}

	// Type 'dash'
	ob.input.HandleKey(input.Key{Type: input.KeyRune, Rune: 'd'})
	ob.input.HandleKey(input.Key{Type: input.KeyRune, Rune: 'a'})
	ob.input.HandleKey(input.Key{Type: input.KeyRune, Rune: 's'})
	ob.input.HandleKey(input.Key{Type: input.KeyRune, Rune: 'h'})
	ob.filter()

	if len(ob.filtered) != 1 || ob.filtered[0].item.Route != "/dashboard" {
		t.Errorf("Expected only /dashboard to match, got %+v", ob.filtered)
	}
}

func TestOmnibarScrollingAndMouse(t *testing.T) {
	ob := NewOmnibar()
	actionExecuted := false
	for i := 0; i < 20; i++ {
		idx := i
		ob.AddItem(OmniItem{
			Title:       fmt.Sprintf("Item %d", idx),
			Description: fmt.Sprintf("Desc %d", idx),
			Action: func() tea.Cmd {
				if idx == 2 {
					actionExecuted = true
				}
				return nil
			},
		})
	}
	ob.Open()

	area := buffer.NewRect(0, 0, 80, 24)
	box := ob.Bounds(area)

	// 1. Test KeyDown scrolling past initial maxVisible window
	for i := 0; i < 10; i++ {
		ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})
	}
	if ob.selectedIndex != 10 {
		t.Errorf("Expected selectedIndex 10, got %d", ob.selectedIndex)
	}
	if ob.scrollOffset == 0 {
		t.Errorf("Expected scrollOffset > 0 after scrolling down, got %d", ob.scrollOffset)
	}

	// 2. Test Mouse wheel up/down
	ob.HandleMouse(tea.MouseMsg{Mouse: input.Mouse{Button: input.MouseWheelUp}}, area)
	if ob.selectedIndex != 9 {
		t.Errorf("Expected selectedIndex 9 after wheel up, got %d", ob.selectedIndex)
	}
	ob.HandleMouse(tea.MouseMsg{Mouse: input.Mouse{Button: input.MouseWheelDown}}, area)
	if ob.selectedIndex != 10 {
		t.Errorf("Expected selectedIndex 10 after wheel down, got %d", ob.selectedIndex)
	}

	// 3. Test click on item to execute
	ob.selectedIndex = 0
	ob.scrollOffset = 0
	// Items start at inner.Y + 2 = box.Y + 1 + 2 = box.Y + 3
	item2Y := box.Y + 3 + 2
	handled, cmd := ob.HandleMouse(tea.MouseMsg{
		Mouse: input.Mouse{
			X:      box.X + 10,
			Y:      item2Y,
			Button: input.MouseLeft,
			Action: input.MousePress,
		},
	}, area)
	if !handled || ob.IsVisible() {
		t.Errorf("Expected click on item to handle and close omnibar")
	}
	if cmd != nil {
		cmd()
	}
	if !actionExecuted {
		t.Errorf("Expected action for Item 2 to be executed on mouse click")
	}

	// 4. Test click outside dismisses omnibar
	ob.Open()
	handled, _ = ob.HandleMouse(tea.MouseMsg{
		Mouse: input.Mouse{
			X:      box.X - 5,
			Y:      box.Y - 5,
			Button: input.MouseLeft,
			Action: input.MousePress,
		},
	}, area)
	if !handled || ob.IsVisible() {
		t.Errorf("Expected outside click to dismiss omnibar")
	}
}

type tickerMsg struct{}

type tickerScreen struct {
	BaseScreen
	tickCount int
}

func (t *tickerScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if _, ok := msg.(tickerMsg); ok {
		t.tickCount++
	}
	return t, nil
}

func TestModalFocusTrapAndBackgroundEvents(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)

	scr := &tickerScreen{}
	wm.Push(scr, router.NewRouteContext("/", r.Session()))

	// Show modal
	alert := AlertModal("Notice", "Testing ticks", nil)
	wm.Update(ShowModalMsg{Modal: alert})

	// Background ticker message sent to WindowManager
	wm.Update(tickerMsg{})

	// The screen MUST receive background ticker event even while modal is open!
	if scr.tickCount != 1 {
		t.Errorf("Expected screen to receive ticker event while modal is active, got %d", scr.tickCount)
	}

	// Confirm modal rendering is bounded and centered
	buf := buffer.NewBuffer(80, 24)
	f := &tea.Frame{Buffer: buf}
	confirm := ConfirmModal("Confirm", "Question?", nil, nil)
	bounds := confirm.Bounds(buf.Area())
	if bounds.Width >= 80 || bounds.Height >= 24 {
		t.Errorf("Modal bounds should be smaller than terminal area, got %+v", bounds)
	}
	confirm.View(f)
}

func TestAccessDeniedScreen(t *testing.T) {
	denied := NewAccessDeniedScreen("Role admin required", "/admin")
	buf := buffer.NewBuffer(80, 24)
	f := &tea.Frame{Buffer: buf}
	denied.View(f)

	// Test pressing 'T' generates ToggleRoleMsg
	_, cmd := denied.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 't'}})
	if cmd == nil {
		t.Fatalf("Expected command when pressing 't' on AccessDeniedScreen")
	}
	msg := cmd()
	if _, ok := msg.(ToggleRoleMsg); !ok {
		t.Errorf("Expected ToggleRoleMsg, got %T", msg)
	}
}

type mockAddressScreen struct {
	mockScreen
	address string
}

func (m *mockAddressScreen) CurrentAddress() string {
	return m.address
}

func TestOmnibarAddressDisplayAndDirectNavigation(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)

	// Screen with address
	scr := &mockAddressScreen{
		mockScreen: mockScreen{name: "AddrScreen"},
		address:    "/files/documents",
	}
	wm.Push(scr, router.NewRouteContext("/files/documents", r.Session()))

	// Toggle Omnibar -> Should sync address from active screen
	wm.Update(ToggleOmnibarMsg{})
	if !wm.Omnibar().IsVisible() {
		t.Fatalf("Omnibar should be visible after ToggleOmnibarMsg")
	}

	if wm.Omnibar().CurrentAddress() != "/files/documents" {
		t.Errorf("Expected current address '/files/documents', got '%s'", wm.Omnibar().CurrentAddress())
	}

	// Render Omnibar to buffer
	buf := buffer.NewBuffer(80, 24)
	f := &tea.Frame{Buffer: buf}
	wm.Omnibar().View(f)

	// Verify that title with address was rendered into buffer
	foundTitle := false
	for y := 0; y < 24; y++ {
		var row []rune
		for x := 0; x < 80; x++ {
			c := buf.Cell(x, y)
			if c != nil && c.Rune != 0 {
				row = append(row, c.Rune)
			} else {
				row = append(row, ' ')
			}
		}
		if strings.Contains(string(row), "Address") {
			foundTitle = true
			break
		}
	}
	if !foundTitle {
		t.Errorf("Expected to find 'Address' in rendered Omnibar buffer")
	}

	// Test typing a drive path: C:\Projects\MyRepo
	wm.Omnibar().input.SetValue(`C:\Projects\MyRepo`)
	handled, cmd := wm.Omnibar().Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	if !handled || cmd == nil {
		t.Fatalf("Expected handled=true and non-nil cmd for Enter on drive path")
	}
	navMsg := cmd()
	if nav, ok := navMsg.(NavigateMsg); !ok || nav.URL != "file:///C:/Projects/MyRepo" {
		t.Errorf("Expected NavigateMsg to file:///C:/Projects/MyRepo, got %+v", navMsg)
	}

	// Test typing a relative path: ./subfolder
	wm.Omnibar().Open()
	wm.Omnibar().input.SetValue("./subfolder")
	handled, cmd = wm.Omnibar().Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	if !handled || cmd == nil {
		t.Fatalf("Expected handled=true and non-nil cmd for Enter on relative path")
	}
	navMsg = cmd()
	if nav, ok := navMsg.(NavigateMsg); !ok || nav.URL != "file:///./subfolder" {
		t.Errorf("Expected NavigateMsg to file:///./subfolder, got %+v", navMsg)
	}
}

type pasteReceiverScreen struct {
	BaseScreen
	receivedPaste string
}

func (p *pasteReceiverScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if paste, ok := msg.(tea.PasteMsg); ok {
		p.receivedPaste = paste.Text
	}
	return p, nil
}

func TestModalPasteTrapAndOmnibarPaste(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)

	bgScreen := &pasteReceiverScreen{}
	wm.Push(bgScreen, router.NewRouteContext("/", r.Session()))

	// 1. Show InputModal
	inputMod := NewInputModal("Title", "Prompt", "", nil, nil)
	wm.Update(ShowModalMsg{Modal: inputMod})

	// 2. Dispatch PasteMsg: must be captured by modal and NOT leak to bgScreen
	wm.Update(tea.PasteMsg{Text: "my-secret-key-1234"})
	if inputMod.input.Value() != "my-secret-key-1234" {
		t.Errorf("Expected modal text input to contain pasted text, got %q", inputMod.input.Value())
	}
	if bgScreen.receivedPaste != "" {
		t.Errorf("Pasted text leaked to background screen behind modal: %q", bgScreen.receivedPaste)
	}

	// 3. Close modal
	wm.Update(CloseModalMsg{})

	// 4. Open Omnibar and test paste
	wm.Omnibar().Open()
	wm.Update(tea.PasteMsg{Text: "/dashboard"})
	if wm.Omnibar().input.Value() != "/dashboard" {
		t.Errorf("Expected Omnibar to receive pasted text, got %q", wm.Omnibar().input.Value())
	}
	if bgScreen.receivedPaste != "" {
		t.Errorf("Pasted text leaked to background screen behind Omnibar: %q", bgScreen.receivedPaste)
	}
}

func TestModal_MouseClicks(t *testing.T) {
	buf := buffer.NewBuffer(80, 24)
	f := &tea.Frame{Buffer: buf}

	// 1. AlertModal mouse click outside button does not dismiss
	dismissed := false
	alert := AlertModal("Notice", "Message", func() tea.Cmd {
		dismissed = true
		return nil
	})
	alert.View(f)

	// Click at (0, 0) - outside OK button
	alert.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: 0, Y: 0}})
	if dismissed {
		t.Fatal("AlertModal should not be dismissed by click outside OK button")
	}

	// Click on OK button
	alertImpl := alert.(*alertModalImpl)
	btn := alertImpl.btnBounds
	alert.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: btn.X + 1, Y: btn.Y}})
	if !dismissed {
		t.Fatal("AlertModal should be dismissed by click on OK button")
	}

	// 2. ConfirmModal mouse clicks
	confirmed := false
	cancelled := false
	confirm := ConfirmModal("Title", "Are you sure?", func() tea.Cmd {
		confirmed = true
		return nil
	}, func() tea.Cmd {
		cancelled = true
		return nil
	})
	confirm.View(f)
	confirmImpl := confirm.(*confirmModalImpl)

	// Click outside both buttons
	confirm.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: 0, Y: 0}})
	if confirmed || cancelled {
		t.Fatal("ConfirmModal should not trigger on click outside buttons")
	}

	// Click Confirm button
	cBtn := confirmImpl.confirmBtnArea
	confirm.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: cBtn.X + 1, Y: cBtn.Y}})
	if !confirmed {
		t.Fatal("ConfirmModal should trigger onConfirm when clicking confirm button")
	}

	// Click Cancel button on fresh modal
	cancelled2 := false
	confirm2 := ConfirmModal("Title", "Are you sure?", nil, func() tea.Cmd {
		cancelled2 = true
		return nil
	})
	confirm2.View(f)
	confirm2Impl := confirm2.(*confirmModalImpl)
	cancelBtn := confirm2Impl.cancelBtnArea
	confirm2.Update(tea.MouseMsg{Mouse: input.Mouse{Action: input.MousePress, Button: input.MouseLeft, X: cancelBtn.X + 1, Y: cancelBtn.Y}})
	if !cancelled2 {
		t.Fatal("ConfirmModal should trigger onCancel when clicking cancel button")
	}
}

type cursorModal struct {
	BaseScreen
	sawArena bool
}

func (m *cursorModal) Bounds(area buffer.Rect) buffer.Rect {
	return buffer.NewRect(2, 2, 20, 5)
}

func (m *cursorModal) BackdropDim() bool { return true }

func (m *cursorModal) View(f *tea.Frame) {
	m.sawArena = f.Arena != nil
	f.ShowCursor(7, 4, 2)
}

func TestWindowManager_ModalCursorAndArenaPropagation(t *testing.T) {
	r := router.NewRouter()
	wm := NewWindowManager(r)
	wm.Push(&mockScreen{name: "Base"}, router.NewRouteContext("/", r.Session()))

	cm := &cursorModal{}
	wm.Update(ShowModalMsg{Modal: cm})

	buf := buffer.NewBuffer(40, 12)
	arena := tea.NewFrameArena(16, 1024)
	f := &tea.Frame{Buffer: buf, Arena: arena}
	wm.View(f)

	if !cm.sawArena {
		t.Fatal("expected f.Arena to be passed into modalFrame")
	}
	if !f.CursorVisible || f.CursorX != 7 || f.CursorY != 4 || f.CursorShape != 2 {
		t.Fatalf("expected modal cursor to propagate to parent frame, got visible=%v x=%d y=%d shape=%d",
			f.CursorVisible, f.CursorX, f.CursorY, f.CursorShape)
	}
}

func runSequenceCmd(t *testing.T, cmd tea.Cmd, wm *WindowManager) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected non-nil command")
	}
	msg := cmd()
	rv := reflect.ValueOf(msg)
	if rv.Type().Name() != "sequenceMsg" || rv.Kind() != reflect.Slice {
		t.Fatalf("expected tea.Sequence (sequenceMsg), got %T", msg)
	}
	for i := 0; i < rv.Len(); i++ {
		subCmd, ok := rv.Index(i).Interface().(tea.Cmd)
		if !ok || subCmd == nil {
			continue
		}
		wm.Update(subCmd())
	}
}

func TestModal_SequenceOrderingAndWrappedBtnBounds(t *testing.T) {
	// Verify AlertModal uses tea.Sequence so CloseModalMsg precedes follow-up ShowModal
	r := router.NewRouter()
	wm := NewWindowManager(r)
	wm.Push(&mockScreen{name: "Home"}, router.NewRouteContext("/", r.Session()))

	followUpModal := AlertModal("FollowUp", "Opened after close", nil)
	firstAlert := AlertModal("First", "Dismiss me", func() tea.Cmd {
		return ShowModal(followUpModal)
	})
	wm.Update(ShowModalMsg{Modal: firstAlert})

	_, cmd := wm.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	runSequenceCmd(t, cmd, wm)
	if wm.activeModal != followUpModal {
		t.Fatalf("expected followUpModal to remain open after AlertModal sequence, got %v", wm.activeModal)
	}

	// Verify ConfirmModal uses tea.Sequence so CloseModalMsg precedes follow-up ShowModal
	followUpConfirm := AlertModal("Confirmed", "Done", nil)
	confirmSeq := ConfirmModal("Seq", "Confirm?", func() tea.Cmd {
		return ShowModal(followUpConfirm)
	}, nil)
	wm.Update(ShowModalMsg{Modal: confirmSeq})
	_, cCmd := wm.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})
	runSequenceCmd(t, cCmd, wm)
	if wm.activeModal != followUpConfirm {
		t.Fatalf("expected followUpConfirm to remain open after ConfirmModal sequence, got %v", wm.activeModal)
	}

	// Verify Bounds and View agree on btnY when message wraps and truncates
	longMsg := strings.Repeat("word ", 40) + "\nline2\nline3\nline4\nline5\nline6"
	alert := AlertModal("Wrapped", longMsg, nil).(*alertModalImpl)
	smallArea := buffer.NewRect(0, 0, 50, 12)
	alert.Bounds(smallArea)
	boundsBtnY := alert.btnBounds.Y

	buf := buffer.NewBuffer(50, 12)
	f := &tea.Frame{Buffer: buf}
	alert.View(f)
	if alert.btnBounds.Y != boundsBtnY {
		t.Fatalf("expected AlertModal btnY from Bounds (%d) to match View (%d)", boundsBtnY, alert.btnBounds.Y)
	}

	confirm := ConfirmModal("Wrapped", longMsg, nil, nil).(*confirmModalImpl)
	confirm.Bounds(smallArea)
	cBoundsBtnY := confirm.confirmBtnArea.Y
	confirm.View(f)
	if confirm.confirmBtnArea.Y != cBoundsBtnY || confirm.cancelBtnArea.Y != cBoundsBtnY {
		t.Fatalf("expected ConfirmModal btnY from Bounds (%d) to match View (%d, %d)",
			cBoundsBtnY, confirm.confirmBtnArea.Y, confirm.cancelBtnArea.Y)
	}
}

func TestOmnibar_HistoryResetDynamicHeightAndTabCompletion(t *testing.T) {
	ob := NewOmnibar()
	for i := 0; i < 20; i++ {
		ob.AddItem(OmniItem{Title: fmt.Sprintf("Item %02d", i), Route: fmt.Sprintf("/i/%d", i)})
	}

	// Simulate submitting a command into history
	ob.Open()
	ob.input.SetValue("/first")
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEnter}})

	// Re-open Omnibar: historyIdx must be reset to -1 so KeyDown navigates items, not history
	ob.Open()
	if ob.historyIdx != -1 {
		t.Fatalf("expected historyIdx=-1 after Open(), got %d", ob.historyIdx)
	}
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})
	if ob.selectedIndex != 1 {
		t.Fatalf("expected KeyDown after Open() to move selectedIndex to 1, got %d (input=%q)", ob.selectedIndex, ob.input.Value())
	}

	// KeyUp back to 0, then KeyUp again enters history at most recent entry
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyUp}})
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyUp}})
	if ob.input.Value() != "/first" {
		t.Fatalf("expected KeyUp at index 0 to recall '/first', got %q", ob.input.Value())
	}

	// Dynamic maxVis from terminal height (tall terminal = 40 rows => maxVis = 12)
	ob.Open()
	ob.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	for i := 0; i < 11; i++ {
		ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})
	}
	if ob.scrollOffset != 0 {
		t.Fatalf("expected scrollOffset=0 at index 11 when terminal height=40 (maxVis=12), got %d", ob.scrollOffset)
	}
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyDown}})
	if ob.scrollOffset != 1 {
		t.Fatalf("expected scrollOffset=1 at index 12 when terminal height=40 (maxVis=12), got %d", ob.scrollOffset)
	}

	// Tab path completion for '..' and Windows/local temp paths
	tmpDir := t.TempDir()
	targetSubdir := filepath.Join(tmpDir, "alpha_dir")
	if err := os.Mkdir(targetSubdir, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	ob.Open()
	ob.input.SetValue("..")
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	if ob.input.Value() != "../" {
		t.Fatalf("expected '..' Tab completion to '../', got %q", ob.input.Value())
	}

	// Absolute / drive path completion (e.g. C:\...\alp -> C:/.../alpha_dir/)
	ob.Open()
	ob.input.SetValue(filepath.Join(tmpDir, "alp"))
	ob.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyTab}})
	want := filepath.ToSlash(targetSubdir) + "/"
	if ob.input.Value() != want {
		t.Fatalf("expected Tab completion %q, got %q", want, ob.input.Value())
	}
}

func TestAccessDeniedScreen_SuggestedRoutesAndEsc(t *testing.T) {
	denied := NewAccessDeniedScreen("Role admin required", "/admin")

	// Neutral default: '1' should NOT navigate to hardcoded /dashboard
	_, cmd := denied.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '1'}})
	if cmd != nil {
		t.Fatalf("expected no command for '1' when no suggested routes are configured, got %v", cmd())
	}

	// 'h' navigates to "/"
	_, cmd = denied.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'h'}})
	if cmd == nil {
		t.Fatal("expected NavigateMsg for 'h'")
	}
	if nav, ok := cmd().(NavigateMsg); !ok || nav.URL != "/" {
		t.Fatalf("expected NavigateMsg(/), got %#v", cmd())
	}

	// Esc sends PopMsg
	_, cmd = denied.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyEsc}})
	if cmd == nil {
		t.Fatal("expected PopMsg for Esc")
	}
	if _, ok := cmd().(PopMsg); !ok {
		t.Fatalf("expected PopMsg, got %T", cmd())
	}

	// SetSuggestedRoutes enables '1'..'9'
	denied.SetSuggestedRoutes("/home", "/help")
	_, cmd = denied.Update(tea.KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: '2'}})
	if cmd == nil {
		t.Fatal("expected NavigateMsg for '2' with suggested routes")
	}
	if nav, ok := cmd().(NavigateMsg); !ok || nav.URL != "/help" {
		t.Fatalf("expected NavigateMsg(/help), got %#v", cmd())
	}

	// Verify View renders Reason on inner.Y without being overwritten by title
	buf := buffer.NewBuffer(80, 24)
	f := &tea.Frame{Buffer: buf}
	denied.View(f)
	var allText strings.Builder
	for y := 0; y < 24; y++ {
		for x := 0; x < 80; x++ {
			if c := buf.Cell(x, y); c != nil && c.Rune != 0 {
				allText.WriteRune(c.Rune)
			}
		}
	}
	rendered := allText.String()
	if !strings.Contains(rendered, "Role admin required") {
		t.Fatalf("expected Reason to appear cleanly in AccessDeniedScreen render")
	}
	if !strings.Contains(rendered, "[1] /home") || !strings.Contains(rendered, "[2] /help") {
		t.Fatalf("expected suggested routes in AccessDeniedScreen render")
	}
}
