package tea

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/baibeicha/goatui/pkg/core/renderer"
	"github.com/baibeicha/goatui/pkg/driver"
	"github.com/baibeicha/goatui/pkg/driver/input"
	"github.com/baibeicha/goatui/pkg/spatial"
)

// Model is the interface implemented by applications running in The Elm Architecture.
type Model interface {
	// Init returns the initial command to run when the program begins.
	Init() Cmd
	// Update processes a message and returns the updated model along with an optional command.
	Update(msg Msg) (Model, Cmd)
	// View renders the application state directly into the provided Frame buffer.
	View(frame *Frame)
}

// ProgramOption configures the program runtime.
type ProgramOption func(*Program)

// WithDriver specifies a custom terminal driver (e.g. testkit.MockDriver).
func WithDriver(d driver.Driver) ProgramOption {
	return func(p *Program) {
		p.driver = d
	}
}

// WithCatchCtrlC configures whether Ctrl+C sends KeyMsg or halts the program immediately.
func WithCatchCtrlC(catch bool) ProgramOption {
	return func(p *Program) {
		p.catchCtrlC = catch
	}
}

// WithKittyKeyboard enables or configures Kitty Keyboard Protocol flags.
// If flags are omitted, input.KittyModeDisambiguateEscapeCodes is used.
func WithKittyKeyboard(flags ...int) ProgramOption {
	return func(p *Program) {
		p.kittyExplicit = true
		p.kittyDisabled = false
		if len(flags) > 0 {
			p.kittyFlags = flags[0]
		} else {
			p.kittyFlags = input.KittyModeDisambiguateEscapeCodes
		}
	}
}

// WithoutKittyKeyboard disables Kitty Keyboard Protocol negotiation.
func WithoutKittyKeyboard() ProgramOption {
	return func(p *Program) {
		p.kittyExplicit = true
		p.kittyDisabled = true
	}
}

// WithFPS caps the render frame rate when fps > 0.
// A value <= 0 disables frame-rate capping and renders immediately per event batch.
func WithFPS(fps int) ProgramOption {
	return func(p *Program) {
		p.fps = fps
	}
}

// Program runs the main event loop for a Model.
type Program struct {
	model         Model
	driver        driver.Driver
	renderer      *renderer.Renderer
	spatial       *spatial.SpatialMap
	frame         *Frame
	msgs          chan Msg
	stopChan      chan struct{}
	stopOnce      sync.Once
	catchCtrlC    bool
	kittyExplicit bool
	kittyDisabled bool
	kittyFlags    int
	fps           int
}

// NewProgram initializes a new TEA program with options.
func NewProgram(initial Model, opts ...ProgramOption) *Program {
	p := &Program{
		model:    initial,
		msgs:     make(chan Msg, 256),
		stopChan: make(chan struct{}),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Send injects a message into the program's event loop from any goroutine.
func (p *Program) Send(msg Msg) {
	if msg == nil {
		return
	}
	select {
	case p.msgs <- msg:
	case <-p.stopChan:
	}
}

// Quit terminates the program event loop.
func (p *Program) Quit() {
	p.Send(QuitMsg{})
}

// Run executes the application event loop until termination.
// In case of an unhandled panic, terminal restore hooks are executed before re-panicking.
func (p *Program) Run(ctx ...context.Context) (Model, error) {
	defer func() {
		if r := recover(); r != nil {
			p.stop()
			// Emergency terminal restore
			driver.TearDown()
			panic(r)
		}
	}()

	var appCtx context.Context
	if len(ctx) > 0 && ctx[0] != nil {
		appCtx = ctx[0]
	} else {
		appCtx = context.Background()
	}

	// Default to OS driver if none provided
	if p.driver == nil {
		var drvOpts []driver.DriverOption
		if p.kittyExplicit {
			if p.kittyDisabled {
				drvOpts = append(drvOpts, driver.WithoutKittyKeyboard())
			} else {
				drvOpts = append(drvOpts, driver.WithKittyFlags(p.kittyFlags))
			}
		} else {
			// By default, GoatUI always prioritizes Kitty Keyboard Protocol
			drvOpts = append(drvOpts, driver.WithKittyFlags(input.KittyModeDisambiguateEscapeCodes))
		}

		drv, err := driver.NewDriver(drvOpts...)
		if err != nil {
			return p.model, fmt.Errorf("failed to initialize terminal driver: %w", err)
		}
		p.driver = drv
	}

	if err := p.driver.Init(); err != nil {
		return p.model, fmt.Errorf("driver init failed: %w", err)
	}
	defer func() {
		_ = p.driver.Close()
	}()

	w, h, err := p.driver.Size()
	if err != nil || w <= 0 || h <= 0 {
		w, h = 80, 24
	}

	p.renderer = renderer.NewRenderer(w, h)
	p.spatial = spatial.NewSpatialMap()
	p.frame = &Frame{
		Buffer:  p.renderer.Back(),
		Spatial: p.spatial,
		Arena:   NewFrameArena(256, 4096),
	}

	// Listen for OS interrupt signals
	sigChan := make(chan os.Signal, 2)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	if runtime.GOOS == "windows" {
		go func() {
			ticker := time.NewTicker(250 * time.Millisecond)
			defer ticker.Stop()
			lastW, lastH, _ := p.driver.Size()
			for {
				select {
				case <-appCtx.Done():
					return
				case <-p.stopChan:
					return
				case <-ticker.C:
					w, h, _ := p.driver.Size()
					if w > 0 && h > 0 && (w != lastW || h != lastH) {
						lastW, lastH = w, h
						p.Send(WindowSizeMsg{Width: w, Height: h})
					}
				}
			}
		}()
	}

	// Ingest driver input events
	go p.eventLoop()

	// Initial WindowSizeMsg dispatch so model and screens have proper initial dimensions
	var initSizeCmd Cmd
	p.model, initSizeCmd = p.model.Update(WindowSizeMsg{Width: w, Height: h})
	if initSizeCmd != nil {
		p.execCmd(initSizeCmd)
	}

	// Initial render
	p.renderFrame()

	// Execute model Init()
	if initCmd := p.model.Init(); initCmd != nil {
		p.execCmd(initCmd)
	}

	const maxDrain = 256
	batch := make([]Msg, 0, maxDrain)

	var frameInterval time.Duration
	if p.fps > 0 {
		frameInterval = time.Second / time.Duration(p.fps)
	}
	lastRender := time.Now()
	dirty := false
	var renderTimer *time.Timer
	var renderTimerC <-chan time.Time
	defer func() {
		if renderTimer != nil {
			renderTimer.Stop()
		}
	}()

	for {
		select {
		case <-appCtx.Done():
			p.stop()
			return p.model, appCtx.Err()

		case <-sigChan:
			p.stop()
			return p.model, nil

		case <-p.stopChan:
			return p.model, nil

		case <-renderTimerC:
			renderTimerC = nil
			if dirty {
				dirty = false
				p.renderFrame()
				lastRender = time.Now()
			}

		case msg := <-p.msgs:
			batch = append(batch[:0], msg)
			for len(batch) < maxDrain {
				select {
				case nextMsg := <-p.msgs:
					batch = append(batch, nextMsg)
				default:
					goto drained
				}
			}
		drained:
			coalesced := coalesceMsgs(batch)
			needsRender := false

			for _, m := range coalesced {
				if m == nil {
					continue
				}

				// Handle QuitMsg
				if _, ok := m.(QuitMsg); ok {
					p.stop()
					return p.model, nil
				}

				// Handle batch / sequence messages
				if b, ok := m.(batchMsg); ok {
					execBatch(b, p.Send)
					continue
				}
				if s, ok := m.(sequenceMsg); ok {
					execSequence(s, p.Send, p.stopChan)
					continue
				}

				// Handle WindowSizeMsg
				if ws, ok := m.(WindowSizeMsg); ok {
					p.renderer.Resize(ws.Width, ws.Height)
				}

				// Dispatch to Model
				var cmd Cmd
				p.model, cmd = p.model.Update(m)
				if cmd != nil {
					p.execCmd(cmd)
				}
				needsRender = true
			}

			if needsRender {
				if frameInterval <= 0 {
					p.renderFrame()
					lastRender = time.Now()
				} else {
					elapsed := time.Since(lastRender)
					if elapsed >= frameInterval {
						if renderTimer != nil {
							if !renderTimer.Stop() {
								select {
								case <-renderTimer.C:
								default:
								}
							}
							renderTimerC = nil
						}
						dirty = false
						p.renderFrame()
						lastRender = time.Now()
					} else {
						dirty = true
						if renderTimerC == nil {
							remaining := frameInterval - elapsed
							if renderTimer == nil {
								renderTimer = time.NewTimer(remaining)
							} else {
								if !renderTimer.Stop() {
									select {
									case <-renderTimer.C:
									default:
									}
								}
								renderTimer.Reset(remaining)
							}
							renderTimerC = renderTimer.C
						}
					}
				}
			}
		}
	}
}

func isMouseMotion(msg Msg) bool {
	m, ok := msg.(MouseMsg)
	return ok && m.Action == input.MouseMotion
}

// coalesceMsgs removes nil entries and collapses consecutive MouseMotion events
// down to the most recent position while preserving the order of all other messages.
func coalesceMsgs(msgs []Msg) []Msg {
	out := msgs[:0]
	for _, msg := range msgs {
		if msg == nil {
			continue
		}
		if len(out) > 0 && isMouseMotion(out[len(out)-1]) && isMouseMotion(msg) {
			out[len(out)-1] = msg
			continue
		}
		out = append(out, msg)
	}
	return out
}

func (p *Program) renderFrame() {
	p.renderer.Back().Reset()
	p.spatial.Reset()
	if p.frame.Arena != nil {
		p.frame.Arena.Reset()
	}
	p.frame.HideCursor()

	p.model.View(p.frame)
	if p.frame.Buffer != nil {
		p.frame.Buffer.RenderOverlays()
	}

	if p.frame.CursorVisible {
		p.renderer.ShowCursor(p.frame.CursorX, p.frame.CursorY, renderer.CursorShape(p.frame.CursorShape))
	} else {
		p.renderer.HideCursor()
	}

	_ = p.renderer.Render(p.driver.Writer())
	_ = p.driver.Flush()
}

func (p *Program) execCmd(cmd Cmd) {
	if cmd == nil {
		return
	}
	go func() {
		if msg := cmd(); msg != nil {
			p.Send(msg)
		}
	}()
}

func (p *Program) eventLoop() {
	for {
		select {
		case <-p.stopChan:
			return
		case ev, ok := <-p.driver.Events():
			if !ok {
				return
			}
			p.handleDriverEvent(ev)
		}
	}
}

func (p *Program) handleDriverEvent(ev input.Event) {
	switch ev.Type {
	case input.EventKey:
		// Default exit on Ctrl+C unless explicitly caught (only on press/repeat, not release)
		if !p.catchCtrlC && (ev.Key.IsPress() || ev.Key.IsRepeat()) && ev.Key.Type == input.KeyRune && ev.Key.Rune == 'c' && ev.Key.HasCtrl() {
			p.Quit()
			return
		}
		p.Send(KeyMsg{Key: ev.Key})

	case input.EventMouse:
		// HitMsg is dispatched only on left mouse press (a deliberate click action).
		// This guarantees that 1 physical click = exactly 1 HitMsg, eliminating duplicate triggering on mouse release.
		if ev.Mouse.Action == input.MousePress && ev.Mouse.Button == input.MouseLeft {
			if hit, ok := p.spatial.HitTest(ev.Mouse.X, ev.Mouse.Y); ok {
				p.Send(HitMsg{Target: hit, Mouse: ev.Mouse})
			}
		}
		p.Send(MouseMsg{Mouse: ev.Mouse})

	case input.EventResize:
		p.Send(WindowSizeMsg{Width: ev.Width, Height: ev.Height})

	case input.EventPaste:
		p.Send(PasteMsg{Text: ev.PasteText})

	case input.EventFocus:
		p.Send(FocusMsg{})

	case input.EventBlur:
		p.Send(BlurMsg{})

	case input.EventKittyMode:
		p.Send(KittyModeMsg{Flags: ev.KittyFlags})
	}
}

func (p *Program) stop() {
	p.stopOnce.Do(func() {
		close(p.stopChan)
	})
}
