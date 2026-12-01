package tea

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/baibeicha/goatui/pkg/core/buffer"
	"github.com/baibeicha/goatui/pkg/core/cell"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/style"
	"github.com/baibeicha/goatui/pkg/testkit"
)

type testCounterModel struct {
	count   int
	clicked bool
}

func (m testCounterModel) Init() Cmd {
	return nil
}

func (m testCounterModel) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case KeyMsg:
		if msg.Rune == '+' {
			m.count++
		}
		if msg.Rune == 'q' {
			return m, Quit
		}
	case HitMsg:
		if msg.Target.ID == "inc-btn" {
			m.clicked = true
			m.count += 10
		}
	}
	return m, nil
}

func (m testCounterModel) View(f *Frame) {
	// Draw counter
	st := style.NewStyle().Bold(true)
	st.Draw(f.Buffer, buffer.NewRect(0, 0, 20, 1), "Counter App")

	// Register interactive button at (5, 2, 10, 1)
	btnRect := buffer.NewRect(5, 2, 10, 1)
	st.Draw(f.Buffer, btnRect, "[+10 Button]")
	f.RegisterHit("inc-btn", btnRect, 1, nil)
}

func TestProgramCounterAndMouseHit(t *testing.T) {
	mock := testkit.NewMockDriver(80, 24)
	initial := testCounterModel{}

	prog := NewProgram(initial, WithDriver(mock))

	done := make(chan Model, 1)
	go func() {
		finalModel, err := prog.Run()
		if err != nil {
			t.Errorf("Program.Run failed: %v", err)
		}
		done <- finalModel
	}()

	// Wait for initial render
	time.Sleep(20 * time.Millisecond)

	// Verify initial frame drawn
	out := mock.OutString()
	if !strings.Contains(out, "Counter App") {
		t.Errorf("Expected 'Counter App' in mock output, got: %q", out)
	}

	// 1. Send Key '+'
	mock.SendRune('+')
	time.Sleep(10 * time.Millisecond)

	// 2. Send Mouse Press AND Release inside registered button at (7, 2)
	mock.SendMouse(7, 2, input.MouseLeft, input.MousePress, cell.AttrNone)
	time.Sleep(10 * time.Millisecond)
	mock.SendMouse(7, 2, input.MouseLeft, input.MouseRelease, cell.AttrNone)
	time.Sleep(10 * time.Millisecond)

	// 3. Send Key 'q' to quit
	mock.SendRune('q')

	select {
	case final := <-done:
		m := final.(testCounterModel)
		if m.count != 11 { // 1 from '+', 10 from button click
			t.Errorf("Expected count = 11, got %d", m.count)
		}
		if !m.clicked {
			t.Errorf("Expected button to be clicked via HitMsg")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Program did not quit in time")
	}
}

type testKittyModel struct {
	kittyFlags int
	gotKitty   bool
}

func (m testKittyModel) Init() Cmd { return nil }
func (m testKittyModel) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case KittyModeMsg:
		m.gotKitty = true
		m.kittyFlags = msg.Flags
		return m, Quit
	}
	return m, nil
}
func (m testKittyModel) View(f *Frame) {}

func TestProgramKittyOptionsAndMsg(t *testing.T) {
	mock := testkit.NewMockDriver(80, 24)
	initial := testKittyModel{}

	prog := NewProgram(initial, WithDriver(mock), WithKittyKeyboard(input.KittyModeDisambiguateEscapeCodes|input.KittyModeReportEventTypes))
	if !prog.kittyExplicit || prog.kittyDisabled || prog.kittyFlags != 3 {
		t.Fatalf("WithKittyKeyboard failed on Program")
	}

	progNoKitty := NewProgram(initial, WithoutKittyKeyboard())
	if !progNoKitty.kittyExplicit || !progNoKitty.kittyDisabled {
		t.Fatalf("WithoutKittyKeyboard failed on Program")
	}

	done := make(chan Model, 1)
	go func() {
		finalModel, err := prog.Run()
		if err != nil {
			t.Errorf("Program.Run failed: %v", err)
		}
		done <- finalModel
	}()

	time.Sleep(20 * time.Millisecond)

	// Inject KittyMode event into driver
	prog.Send(KittyModeMsg{Flags: 3})

	select {
	case final := <-done:
		m := final.(testKittyModel)
		if !m.gotKitty || m.kittyFlags != 3 {
			t.Fatalf("Expected KittyModeMsg with flags 3, got: %+v", m)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Program did not receive KittyModeMsg in time")
	}
}

func TestCoalesceMsgsMouseMotion(t *testing.T) {
	motion := func(x, y int) MouseMsg {
		return MouseMsg{Mouse: input.Mouse{X: x, Y: y, Action: input.MouseMotion}}
	}
	press := func(x, y int) MouseMsg {
		return MouseMsg{Mouse: input.Mouse{X: x, Y: y, Button: input.MouseLeft, Action: input.MousePress}}
	}
	drag := func(x, y int) MouseMsg {
		return MouseMsg{Mouse: input.Mouse{X: x, Y: y, Button: input.MouseLeft, Action: input.MouseDrag}}
	}

	msgs := []Msg{
		motion(1, 1),
		nil,
		motion(2, 2),
		motion(3, 3),
		press(3, 3),
		motion(4, 4),
		motion(5, 5),
		drag(6, 6),
		drag(7, 7),
		KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'a'}},
		motion(8, 8),
		motion(9, 9),
	}

	got := coalesceMsgs(msgs)
	if len(got) != 7 {
		t.Fatalf("expected 7 coalesced messages, got %d: %+v", len(got), got)
	}

	if m := got[0].(MouseMsg); m.X != 3 || m.Y != 3 || m.Action != input.MouseMotion {
		t.Errorf("expected coalesced motion(3,3) at index 0, got %+v", m)
	}
	if m := got[1].(MouseMsg); m.X != 3 || m.Y != 3 || m.Action != input.MousePress {
		t.Errorf("expected press(3,3) at index 1, got %+v", m)
	}
	if m := got[2].(MouseMsg); m.X != 5 || m.Y != 5 || m.Action != input.MouseMotion {
		t.Errorf("expected coalesced motion(5,5) at index 2, got %+v", m)
	}
	if m := got[3].(MouseMsg); m.X != 6 || m.Y != 6 || m.Action != input.MouseDrag {
		t.Errorf("expected drag(6,6) at index 3, got %+v", m)
	}
	if m := got[4].(MouseMsg); m.X != 7 || m.Y != 7 || m.Action != input.MouseDrag {
		t.Errorf("expected drag(7,7) at index 4, got %+v", m)
	}
	if k := got[5].(KeyMsg); k.Rune != 'a' {
		t.Errorf("expected KeyMsg('a') at index 5, got %+v", k)
	}
	if m := got[6].(MouseMsg); m.X != 9 || m.Y != 9 || m.Action != input.MouseMotion {
		t.Errorf("expected coalesced motion(9,9) at index 6, got %+v", m)
	}
}

type motionCoalesceModel struct {
	motions []input.Mouse
	renders *atomic.Int32
}

func (m motionCoalesceModel) Init() Cmd { return nil }

func (m motionCoalesceModel) Update(msg Msg) (Model, Cmd) {
	switch msg := msg.(type) {
	case MouseMsg:
		if msg.Action == input.MouseMotion {
			m.motions = append(m.motions, msg.Mouse)
		}
	}
	return m, nil
}

func (m motionCoalesceModel) View(f *Frame) {
	m.renders.Add(1)
}

func TestProgramMouseMotionCoalescing(t *testing.T) {
	mock := testkit.NewMockDriver(80, 24)
	renders := &atomic.Int32{}
	prog := NewProgram(motionCoalesceModel{renders: renders}, WithDriver(mock))

	// Pre-queue 10 consecutive MouseMotion events and a QuitMsg before Run()
	// so they are drained together in one batch.
	for i := 1; i <= 10; i++ {
		prog.Send(MouseMsg{Mouse: input.Mouse{X: i, Y: i * 2, Action: input.MouseMotion}})
	}
	prog.Send(QuitMsg{})

	finalModel, err := prog.Run()
	if err != nil {
		t.Fatalf("Program.Run failed: %v", err)
	}

	m := finalModel.(motionCoalesceModel)
	if len(m.motions) != 1 {
		t.Fatalf("expected 1 coalesced MouseMotion update, got %d (%+v)", len(m.motions), m.motions)
	}
	if m.motions[0].X != 10 || m.motions[0].Y != 20 {
		t.Fatalf("expected last MouseMotion (10, 20), got (%d, %d)", m.motions[0].X, m.motions[0].Y)
	}
	if renders.Load() != 1 {
		t.Fatalf("expected only initial render (1) when batch ends with QuitMsg, got %d", renders.Load())
	}
}

type fpsModel struct {
	updates int
	renders *atomic.Int32
}

func (m fpsModel) Init() Cmd { return nil }
func (m fpsModel) Update(msg Msg) (Model, Cmd) {
	if _, ok := msg.(KeyMsg); ok {
		m.updates++
	}
	return m, nil
}
func (m fpsModel) View(f *Frame) {
	m.renders.Add(1)
	style.NewStyle().Draw(f.Buffer, buffer.NewRect(0, 0, 20, 1), "FPS Test")
}

func TestProgramWithFPS(t *testing.T) {
	mock := testkit.NewMockDriver(80, 24)
	renders := &atomic.Int32{}
	prog := NewProgram(fpsModel{renders: renders}, WithDriver(mock), WithFPS(20)) // 50ms interval
	if prog.fps != 20 {
		t.Fatalf("expected fps=20, got %d", prog.fps)
	}

	done := make(chan Model, 1)
	go func() {
		finalModel, err := prog.Run()
		if err != nil {
			t.Errorf("Program.Run failed: %v", err)
		}
		done <- finalModel
	}()

	time.Sleep(15 * time.Millisecond)

	// Send 10 separate key updates spaced by 2ms (all within 50ms frame window)
	for i := 0; i < 10; i++ {
		prog.Send(KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'x'}})
		time.Sleep(2 * time.Millisecond)
	}

	// Wait past the 50ms frame interval so the deferred render fires
	time.Sleep(70 * time.Millisecond)
	prog.Quit()

	select {
	case final := <-done:
		m := final.(fpsModel)
		if m.updates != 10 {
			t.Fatalf("expected 10 updates, got %d", m.updates)
		}
		// Initial render + capped renders should be far fewer than 11
		if r := renders.Load(); r < 2 || r > 4 {
			t.Fatalf("expected capped render count in [2, 4], got %d", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Program did not quit in time")
	}
}

type seqStopModel struct {
	seq Cmd
}

func (m seqStopModel) Init() Cmd { return m.seq }
func (m seqStopModel) Update(msg Msg) (Model, Cmd) {
	return m, nil
}
func (m seqStopModel) View(f *Frame) {}

func TestSequenceMsgEarlyExitOnQuit(t *testing.T) {
	mock := testkit.NewMockDriver(80, 24)

	var step1Ran atomic.Bool
	var step2Ran atomic.Bool
	var step3Ran atomic.Bool
	step1Done := make(chan struct{})

	seq := Sequence(
		func() Msg {
			step1Ran.Store(true)
			close(step1Done)
			return QuitMsg{}
		},
		func() Msg {
			// Wait long enough for Run() to process QuitMsg and close stopChan
			time.Sleep(30 * time.Millisecond)
			step2Ran.Store(true)
			return KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'b'}}
		},
		func() Msg {
			step3Ran.Store(true)
			return KeyMsg{Key: input.Key{Type: input.KeyRune, Rune: 'c'}}
		},
	)

	prog := NewProgram(seqStopModel{seq: seq}, WithDriver(mock))
	_, err := prog.Run()
	if err != nil {
		t.Fatalf("Program.Run failed: %v", err)
	}

	<-step1Done
	// Wait past step2's sleep to verify step3 never starts after stopChan closes
	time.Sleep(60 * time.Millisecond)

	if !step1Ran.Load() {
		t.Fatal("expected step 1 to run")
	}
	if step3Ran.Load() {
		t.Fatal("expected sequenceMsg to exit early on stopChan before step 3")
	}
}

