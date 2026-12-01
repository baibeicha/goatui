//go:build linux

package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

type linuxPTY struct {
	mu     sync.Mutex
	ptmx   *os.File
	cmd    *exec.Cmd
	closed bool
}

func (p *linuxPTY) Read(b []byte) (int, error) {
	return p.ptmx.Read(b)
}

func (p *linuxPTY) Write(b []byte) (int, error) {
	return p.ptmx.Write(b)
}

func (p *linuxPTY) Resize(cols, rows int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.ptmx == nil {
		return nil
	}
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	ws := &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	}
	return unix.IoctlSetWinsize(int(p.ptmx.Fd()), unix.TIOCSWINSZ, ws)
}

func (p *linuxPTY) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	if p.ptmx != nil {
		_ = p.ptmx.Close()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	return nil
}

func (p *linuxPTY) Wait() (*os.ProcessState, error) {
	if p.cmd != nil {
		err := p.cmd.Wait()
		return p.cmd.ProcessState, err
	}
	return nil, nil
}

func (p *linuxPTY) Process() *os.Process {
	if p.cmd != nil {
		return p.cmd.Process
	}
	return nil
}

// startPlatformShell allocates a Linux PTY via /dev/ptmx without CGO,
// falling back to a piped command if PTY setup fails.
func startPlatformShell(shellPath, cwd string, cols, rows int) (PTYSession, error) {
	ptmxFd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return startUnixPiped(shellPath, cwd)
	}
	ptmx := os.NewFile(uintptr(ptmxFd), "/dev/ptmx")

	ptyNum, err := unix.IoctlGetInt(int(ptmx.Fd()), unix.TIOCGPTN)
	if err != nil {
		_ = ptmx.Close()
		return startUnixPiped(shellPath, cwd)
	}

	if err := unix.IoctlSetPointerInt(int(ptmx.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		_ = ptmx.Close()
		return startUnixPiped(shellPath, cwd)
	}

	ws := &unix.Winsize{
		Row: uint16(rows),
		Col: uint16(cols),
	}
	_ = unix.IoctlSetWinsize(int(ptmx.Fd()), unix.TIOCSWINSZ, ws)

	slavePath := fmt.Sprintf("/dev/pts/%d", ptyNum)
	slaveFd, err := unix.Open(slavePath, unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		_ = ptmx.Close()
		return startUnixPiped(shellPath, cwd)
	}
	slave := os.NewFile(uintptr(slaveFd), slavePath)

	cmd := exec.Command(shellPath)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
		Ctty:    0,
	}

	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		_ = ptmx.Close()
		return startUnixPiped(shellPath, cwd)
	}

	_ = slave.Close()

	return &linuxPTY{
		ptmx: ptmx,
		cmd:  cmd,
	}, nil
}
