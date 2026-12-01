//go:build windows

package driver

import (
	"bufio"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/baibeicha/goatui/pkg/driver/input"
	"golang.org/x/sys/windows"
)

type rawConsoleReader struct {
	handle         windows.Handle
	stopEvent      windows.Handle
	fallback       io.Reader
	utf16Buf       []uint16
	utf8Buf        []byte
	savedSurrogate rune
}

func newRawConsoleReader(h windows.Handle, fallback io.Reader, stopEvent windows.Handle) io.Reader {
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return fallback
	}
	return &rawConsoleReader{
		handle:    h,
		stopEvent: stopEvent,
		fallback:  fallback,
		utf16Buf:  make([]uint16, 256),
		utf8Buf:   make([]byte, 0, 1024),
	}
}

func (r *rawConsoleReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	for len(r.utf8Buf) == 0 {
		if r.stopEvent != 0 {
			ev, err := windows.WaitForMultipleObjects([]windows.Handle{r.handle, r.stopEvent}, false, windows.INFINITE)
			if err != nil || ev == windows.WAIT_FAILED || ev == windows.WAIT_OBJECT_0+1 {
				return 0, io.EOF
			}
		}

		var nw uint32
		err := windows.ReadConsole(r.handle, &r.utf16Buf[0], uint32(len(r.utf16Buf)), &nw, nil)
		if err != nil {
			if r.fallback != nil && err != windows.ERROR_OPERATION_ABORTED {
				return r.fallback.Read(p)
			}
			return 0, err
		}
		if nw == 0 {
			return 0, nil
		}

		u16 := r.utf16Buf[:nw]
		for i := 0; i < len(u16); i++ {
			rn := rune(u16[i])
			if r.savedSurrogate != 0 {
				rn = utf16.DecodeRune(r.savedSurrogate, rn)
				r.savedSurrogate = 0
			} else if utf16.IsSurrogate(rn) {
				if i+1 < len(u16) {
					rn = utf16.DecodeRune(rn, rune(u16[i+1]))
					i++
				} else {
					r.savedSurrogate = rn
					continue
				}
			}
			// Important: Preserve 0x1A (Ctrl-Z) and all other control characters.
			// Go standard library's internal/poll.fd_windows.go strips 0x1A when reading
			// from *os.File console handles, breaking Ctrl+Z in cmd.exe.
			r.utf8Buf = utf8.AppendRune(r.utf8Buf, rn)
		}
	}

	n := copy(p, r.utf8Buf)
	r.utf8Buf = r.utf8Buf[n:]
	return n, nil
}

type windowsDriver struct {
	mu             sync.Mutex
	hStdin         windows.Handle
	hStdout        windows.Handle
	conInFile      *os.File
	conOutFile     *os.File
	inReader       io.Reader
	origInMode     uint32
	origOutMode    uint32
	hasOrigInMode  bool
	hasOrigOutMode bool
	stopEvent      windows.Handle
	readStarted    bool
	readDone       chan struct{}
	closed         atomic.Bool
	parser         *input.Parser
	events         chan input.Event
	closeOnce      sync.Once
	stopChan       chan struct{}
	outWriter      *bufio.Writer
	cfg            DriverConfig
}

// NewDriver creates an OS terminal driver for Windows.
func NewDriver(opts ...DriverOption) (Driver, error) {
	cfg := DefaultDriverConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	hIn := windows.Handle(os.Stdin.Fd())
	hOut := windows.Handle(os.Stdout.Fd())
	var conInFile *os.File
	var conOutFile *os.File
	inReader := io.Reader(os.Stdin)
	outWriter := bufio.NewWriterSize(os.Stdout, 32768)

	// If stdin is not a console (e.g. piped like "cd d:\goatui | cls | goatui"),
	// connect directly to CONIN$ so keyboard input remains interactive.
	var mode uint32
	if err := windows.GetConsoleMode(hIn, &mode); err != nil {
		if f, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
			conInFile = f
			hIn = windows.Handle(f.Fd())
			inReader = newRawConsoleReader(hIn, f, 0)
		}
	} else {
		inReader = newRawConsoleReader(hIn, os.Stdin, 0)
	}

	// If stdout is not a console, connect to CONOUT$
	if err := windows.GetConsoleMode(hOut, &mode); err != nil {
		if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			conOutFile = f
			hOut = windows.Handle(f.Fd())
			outWriter = bufio.NewWriterSize(f, 32768)
		}
	}

	return &windowsDriver{
		hStdin:     hIn,
		hStdout:    hOut,
		conInFile:  conInFile,
		conOutFile: conOutFile,
		inReader:   inReader,
		parser:     input.NewParser(),
		events:     make(chan input.Event, 256),
		stopChan:   make(chan struct{}),
		outWriter:  outWriter,
		cfg:        cfg,
	}, nil
}

func (d *windowsDriver) Init() error {
	d.mu.Lock()
	if d.closed.Load() {
		d.mu.Unlock()
		return nil
	}

	// Save initial console modes
	var origIn uint32
	if err := windows.GetConsoleMode(d.hStdin, &origIn); err == nil {
		d.origInMode = origIn
		d.hasOrigInMode = true
	} else {
		// Not a real console (e.g. pipes in test or IDE): proceed gracefully
		d.origInMode = 0
		d.hasOrigInMode = false
	}

	var origOut uint32
	if err := windows.GetConsoleMode(d.hStdout, &origOut); err == nil {
		d.origOutMode = origOut
		d.hasOrigOutMode = true
	} else {
		d.origOutMode = 0
		d.hasOrigOutMode = false
	}

	// Configure stdout for Virtual Terminal Processing
	outMode := d.origOutMode | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	_ = windows.SetConsoleMode(d.hStdout, outMode)

	// Configure stdin: disable echo and line input, enable VT input and mouse input
	inMode := uint32(windows.ENABLE_EXTENDED_FLAGS | windows.ENABLE_VIRTUAL_TERMINAL_INPUT | windows.ENABLE_WINDOW_INPUT | windows.ENABLE_MOUSE_INPUT)
	_ = windows.SetConsoleMode(d.hStdin, inMode)

	if ev, err := windows.CreateEvent(nil, 1, 0, nil); err == nil {
		d.stopEvent = ev
		if r, ok := d.inReader.(*rawConsoleReader); ok {
			r.stopEvent = ev
		}
	}

	d.readDone = make(chan struct{})
	d.readStarted = true
	d.mu.Unlock()

	// Register emergency teardown hook
	RegisterTeardown(func() {
		_ = d.Close()
	})

	// Enter alternate screen, clear screen, hide cursor, disable auto-wrap, enable SGR-1006 mouse, focus tracking & bracketed paste
	initSeq := "\x1b[?1049h" + // Enter alternate screen
		"\x1b[2J\x1b[H" + // Clear screen and position cursor at home (1,1)
		"\x1b[?25l" + // Hide cursor
		"\x1b[?7l" + // Disable line auto-wrap (DECAWM)
		"\x1b[?1000h\x1b[?1003h\x1b[?1006h" + // SGR-1006 Mouse (1003h any-event tracking for hover)
		"\x1b[?1004h" + // Focus tracking
		"\x1b[?2004h" // Bracketed paste

	if !d.cfg.DisableKitty {
		// Push Kitty Keyboard Protocol flags onto the alternate screen stack and query status
		initSeq += input.KittyPushFlags(d.cfg.KittyFlags) + input.KittyQuery()
	}

	_, _ = d.outWriter.WriteString(initSeq)
	_ = d.outWriter.Flush()

	// Start asynchronous reader
	go d.readLoop()

	return nil
}

func (d *windowsDriver) Close() error {
	d.closeOnce.Do(func() {
		d.closed.Store(true)
		close(d.stopChan)

		// Restore normal screen, show cursor, re-enable auto-wrap, disable mouse, disable focus, disable sync
		exitSeq := "\x1b[?1006l\x1b[?1003l\x1b[?1002l\x1b[?1000l" +
			"\x1b[?1004l\x1b[?2026l" +
			"\x1b[?2004l" +
			"\x1b[?7h" // Re-enable auto-wrap

		if !d.cfg.DisableKitty {
			exitSeq += input.KittyDisable()
		}

		exitSeq += "\x1b[?1049l" + // Exit alternate screen
			"\x1b[?25h\x1b[0m" // Show cursor and reset styles

		_, _ = d.outWriter.WriteString(exitSeq)
		_ = d.outWriter.Flush()

		d.mu.Lock()
		hIn := d.hStdin
		hOut := d.hStdout
		origIn := d.origInMode
		hasOrigIn := d.hasOrigInMode
		origOut := d.origOutMode
		hasOrigOut := d.hasOrigOutMode
		conIn := d.conInFile
		conOut := d.conOutFile
		stopEv := d.stopEvent
		readStarted := d.readStarted
		readDone := d.readDone

		d.conInFile = nil
		d.conOutFile = nil
		d.inReader = nil
		d.hStdin = 0
		d.hStdout = 0
		d.stopEvent = 0
		d.hasOrigInMode = false
		d.hasOrigOutMode = false
		d.mu.Unlock()

		// Restore original console modes before closing owned handles
		if hasOrigIn && hIn != 0 {
			_ = windows.SetConsoleMode(hIn, origIn)
		}
		if hasOrigOut && hOut != 0 {
			_ = windows.SetConsoleMode(hOut, origOut)
		}

		// Wake up readLoop before closing handles so handle lifetime stays valid
		if stopEv != 0 {
			_ = windows.SetEvent(stopEv)
		}
		if hIn != 0 {
			_ = windows.CancelIoEx(hIn, nil)
		}

		readExited := !readStarted
		if readStarted && readDone != nil {
			select {
			case <-readDone:
				readExited = true
			case <-time.After(100 * time.Millisecond):
			}
		}

		if conIn != nil {
			_ = conIn.Close()
		}
		if conOut != nil {
			_ = conOut.Close()
		}
		if !readExited && readDone != nil {
			select {
			case <-readDone:
				readExited = true
			case <-time.After(50 * time.Millisecond):
			}
		}
		if stopEv != 0 && readExited {
			_ = windows.CloseHandle(stopEv)
		}
	})
	return nil
}

func (d *windowsDriver) Size() (int, int, error) {
	d.mu.Lock()
	hOut := d.hStdout
	closed := d.closed.Load()
	d.mu.Unlock()

	if !closed && hOut != 0 {
		var csbi windows.ConsoleScreenBufferInfo
		if err := windows.GetConsoleScreenBufferInfo(hOut, &csbi); err == nil {
			w := int(csbi.Window.Right - csbi.Window.Left + 1)
			h := int(csbi.Window.Bottom - csbi.Window.Top + 1)
			if w > 0 && h > 0 {
				return w, h, nil
			}
		}
	}
	// Fallback to standard 80x24 terminal dimensions
	return 80, 24, nil
}

func (d *windowsDriver) Events() <-chan input.Event {
	return d.events
}

func (d *windowsDriver) Writer() io.Writer {
	return d.outWriter
}

func (d *windowsDriver) Flush() error {
	return d.outWriter.Flush()
}

func (d *windowsDriver) readLoop() {
	defer close(d.readDone)
	buf := make([]byte, 1024)
	for {
		d.mu.Lock()
		if d.closed.Load() {
			d.mu.Unlock()
			return
		}
		reader := d.inReader
		d.mu.Unlock()
		if reader == nil {
			return
		}

		n, err := reader.Read(buf)
		if err != nil {
			if d.closed.Load() {
				return
			}
			// If reading from pipe returned EOF, switch to CONIN$ if not already done
			d.mu.Lock()
			alreadyHasConIn := d.conInFile != nil || d.closed.Load()
			d.mu.Unlock()
			if !alreadyHasConIn {
				if conIn, ferr := os.OpenFile("CONIN$", os.O_RDWR, 0); ferr == nil {
					d.mu.Lock()
					if d.closed.Load() || d.conInFile != nil {
						d.mu.Unlock()
						_ = conIn.Close()
						return
					}
					d.conInFile = conIn
					d.hStdin = windows.Handle(conIn.Fd())
					var orig uint32
					if err := windows.GetConsoleMode(d.hStdin, &orig); err == nil {
						d.origInMode = orig
						d.hasOrigInMode = true
					}
					inMode := uint32(windows.ENABLE_EXTENDED_FLAGS | windows.ENABLE_VIRTUAL_TERMINAL_INPUT | windows.ENABLE_WINDOW_INPUT | windows.ENABLE_MOUSE_INPUT)
					_ = windows.SetConsoleMode(d.hStdin, inMode)
					d.inReader = newRawConsoleReader(d.hStdin, conIn, d.stopEvent)
					d.mu.Unlock()
					continue
				}
			}
			return
		}
		if n == 0 {
			continue
		}
		d.parser.Parse(buf[:n], func(ev input.Event) {
			select {
			case d.events <- ev:
			case <-d.stopChan:
			}
		})
	}
}
