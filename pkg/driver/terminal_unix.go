//go:build !windows

package driver

import (
	"bufio"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/baibeicha/goatui/pkg/driver/input"
	"golang.org/x/sys/unix"
)

type unixDriver struct {
	mu          sync.Mutex
	inFd        int
	outFd       int
	ttyFile     *os.File
	wakeR       *os.File
	wakeW       *os.File
	wakeRFd     int
	closed      bool
	origTermios *unix.Termios
	parser      *input.Parser
	events      chan input.Event
	closeOnce   sync.Once
	stopChan    chan struct{}
	wg          sync.WaitGroup
	sigChan     chan os.Signal
	outWriter   *bufio.Writer
	cfg         DriverConfig
}

// NewDriver creates an OS terminal driver for POSIX systems (Linux/macOS/BSD).
func NewDriver(opts ...DriverOption) (Driver, error) {
	cfg := DefaultDriverConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	inFd := int(os.Stdin.Fd())
	outFd := int(os.Stdout.Fd())
	outWriter := bufio.NewWriterSize(os.Stdout, 32768)
	var ttyFile *os.File

	_, inErr := unix.IoctlGetTermios(inFd, tcgets)
	_, outErr := unix.IoctlGetTermios(outFd, tcgets)
	if inErr != nil || outErr != nil {
		if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
			ttyFile = tty
			if inErr != nil {
				inFd = int(tty.Fd())
			}
			if outErr != nil {
				outFd = int(tty.Fd())
				outWriter = bufio.NewWriterSize(tty, 32768)
			}
		}
	}

	return &unixDriver{
		inFd:      inFd,
		outFd:     outFd,
		ttyFile:   ttyFile,
		wakeRFd:   -1,
		parser:    input.NewParser(),
		events:    make(chan input.Event, 256),
		stopChan:  make(chan struct{}),
		sigChan:   make(chan os.Signal, 4),
		outWriter: outWriter,
		cfg:       cfg,
	}, nil
}

func (d *unixDriver) Init() error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}

	termios, err := unix.IoctlGetTermios(d.inFd, tcgets)
	if err == nil {
		d.origTermios = termios
		raw := *termios
		// Disable echo, canonical mode, extended input, signals
		raw.Lflag &^= unix.ECHO | unix.ICANON | unix.IEXTEN | unix.ISIG
		// Disable flow control and CR to NL mapping
		raw.Iflag &^= unix.IXON | unix.ICRNL | unix.BRKINT | unix.INPCK | unix.ISTRIP
		// Set 8-bit chars
		raw.Cflag |= unix.CS8
		// Read at least 1 byte, no timeout
		raw.Cc[unix.VMIN] = 1
		raw.Cc[unix.VTIME] = 0

		_ = unix.IoctlSetTermios(d.inFd, tcsets, &raw)
	}

	wakeR, wakeW, err := os.Pipe()
	if err != nil {
		d.mu.Unlock()
		return err
	}
	d.wakeR = wakeR
	d.wakeW = wakeW
	d.wakeRFd = int(wakeR.Fd())
	d.wg.Add(2)
	d.mu.Unlock()

	// Register teardown hook
	RegisterTeardown(func() {
		_ = d.Close()
	})

	// Listen for SIGWINCH window resize signals
	signal.Notify(d.sigChan, syscall.SIGWINCH)
	go d.signalLoop()

	// Enter alternate screen, clear screen, hide cursor, disable auto-wrap, enable mouse, focus tracking & bracketed paste
	initSeq := "\x1b[?1049h" +
		"\x1b[2J\x1b[H" +
		"\x1b[?25l" +
		"\x1b[?7l" + // Disable line auto-wrap (DECAWM)
		"\x1b[?1000h\x1b[?1003h\x1b[?1006h" +
		"\x1b[?1004h" +
		"\x1b[?2004h"

	if !d.cfg.DisableKitty {
		// Push Kitty Keyboard Protocol flags onto the alternate screen stack and query status
		initSeq += input.KittyPushFlags(d.cfg.KittyFlags) + input.KittyQuery()
	}

	_, _ = d.outWriter.WriteString(initSeq)
	_ = d.outWriter.Flush()

	go d.readLoop()

	return nil
}

func (d *unixDriver) Close() error {
	d.closeOnce.Do(func() {
		close(d.stopChan)
		signal.Stop(d.sigChan)

		// Restore normal screen, show cursor, re-enable auto-wrap, disable mouse, disable focus
		exitSeq := "\x1b[?1006l\x1b[?1003l\x1b[?1002l\x1b[?1000l" +
			"\x1b[?1004l" +
			"\x1b[?2004l" +
			"\x1b[?7h" // Re-enable auto-wrap

		if !d.cfg.DisableKitty {
			exitSeq += input.KittyDisable()
		}

		exitSeq += "\x1b[?1049l" +
			"\x1b[?25h\x1b[0m"

		_, _ = d.outWriter.WriteString(exitSeq)
		_ = d.outWriter.Flush()

		d.mu.Lock()
		d.closed = true
		inFd := d.inFd
		origTermios := d.origTermios
		wakeW := d.wakeW
		wakeR := d.wakeR
		ttyFile := d.ttyFile
		d.wakeW = nil
		d.wakeR = nil
		d.ttyFile = nil
		d.inFd = -1
		d.outFd = -1
		d.wakeRFd = -1
		d.mu.Unlock()

		if origTermios != nil && inFd >= 0 {
			_ = unix.IoctlSetTermios(inFd, tcsets, origTermios)
		}

		if wakeW != nil {
			_, _ = wakeW.Write([]byte{1})
			_ = wakeW.Close()
		}

		d.wg.Wait()

		if wakeR != nil {
			_ = wakeR.Close()
		}
		if ttyFile != nil {
			_ = ttyFile.Close()
		}
	})
	return nil
}

func (d *unixDriver) Size() (int, int, error) {
	d.mu.Lock()
	outFd := d.outFd
	closed := d.closed
	d.mu.Unlock()

	if !closed && outFd >= 0 {
		ws, err := unix.IoctlGetWinsize(outFd, unix.TIOCGWINSZ)
		if err == nil && ws.Col > 0 && ws.Row > 0 {
			return int(ws.Col), int(ws.Row), nil
		}
	}
	return 80, 24, nil
}

func (d *unixDriver) Events() <-chan input.Event {
	return d.events
}

func (d *unixDriver) Writer() io.Writer {
	return d.outWriter
}

func (d *unixDriver) Flush() error {
	return d.outWriter.Flush()
}

func (d *unixDriver) signalLoop() {
	defer d.wg.Done()
	for {
		select {
		case <-d.stopChan:
			return
		case <-d.sigChan:
			w, h, err := d.Size()
			if err == nil {
				select {
				case d.events <- input.Event{
					Type:   input.EventResize,
					Width:  w,
					Height: h,
				}:
				case <-d.stopChan:
					return
				}
			}
		}
	}
}

func (d *unixDriver) readLoop() {
	defer d.wg.Done()

	d.mu.Lock()
	inFd := d.inFd
	wakeRFd := d.wakeRFd
	d.mu.Unlock()

	if inFd < 0 || wakeRFd < 0 {
		return
	}

	buf := make([]byte, 1024)
	fds := []unix.PollFd{
		{Fd: int32(inFd), Events: unix.POLLIN},
		{Fd: int32(wakeRFd), Events: unix.POLLIN},
	}

	for {
		select {
		case <-d.stopChan:
			return
		default:
		}

		fds[0].Revents = 0
		fds[1].Revents = 0

		_, err := unix.Poll(fds, -1)
		if err != nil {
			if err == unix.EINTR {
				continue
			}
			return
		}

		if fds[1].Revents != 0 {
			return
		}
		if fds[0].Revents&(unix.POLLERR|unix.POLLNVAL) != 0 {
			return
		}
		if fds[0].Revents&(unix.POLLIN|unix.POLLHUP) != 0 {
			n, err := unix.Read(inFd, buf)
			if err != nil {
				if err == unix.EINTR || err == unix.EAGAIN {
					continue
				}
				return
			}
			if n == 0 {
				return
			}
			d.parser.Parse(buf[:n], func(ev input.Event) {
				select {
				case d.events <- ev:
				case <-d.stopChan:
				}
			})
		}
	}
}
