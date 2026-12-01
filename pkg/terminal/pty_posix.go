//go:build unix

package terminal

import (
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type unixPipedPTY struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	closed bool
}

func (p *unixPipedPTY) Read(b []byte) (int, error) {
	return p.stdout.Read(b)
}

func (p *unixPipedPTY) Write(b []byte) (int, error) {
	// Piped Unix shells expect LF rather than bare CR from KeyToVT(KeyEnter).
	trans := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == '\r' {
			trans = append(trans, '\n')
			if i+1 < len(b) && b[i+1] == '\n' {
				i++
			}
		} else {
			trans = append(trans, b[i])
		}
	}
	return p.stdin.Write(trans)
}

func (p *unixPipedPTY) Resize(cols, rows int) error {
	return nil
}

func (p *unixPipedPTY) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
	if p.stdout != nil {
		_ = p.stdout.Close()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	return nil
}

func (p *unixPipedPTY) Wait() (*os.ProcessState, error) {
	if p.cmd != nil {
		err := p.cmd.Wait()
		return p.cmd.ProcessState, err
	}
	return nil, nil
}

func (p *unixPipedPTY) Process() *os.Process {
	if p.cmd != nil {
		return p.cmd.Process
	}
	return nil
}

// StartShell launches an interactive shell session on Unix platforms,
// using a PTY when supported and falling back to piped execution if needed.
func StartShell(cwd string, cols, rows int) (PTYSession, error) {
	if cwd == "" {
		cwd = "."
	}
	if cols < 1 {
		cols = 80
	}
	if rows < 1 {
		rows = 24
	}

	arg0 := strings.ToLower(os.Args[0])
	isTest := flag.Lookup("test.v") != nil ||
		strings.HasSuffix(arg0, ".test.exe") ||
		strings.HasSuffix(arg0, ".test")
	forcePiped := os.Getenv("GOATUI_FORCE_PIPED")
	if forcePiped == "" {
		forcePiped = os.Getenv("TAHR_FORCE_PIPED")
	}

	shellPath, err := resolveUnixShell(isTest || forcePiped != "")
	if err != nil {
		return nil, err
	}

	if isTest || forcePiped != "" {
		return startUnixPiped(shellPath, cwd)
	}

	return startPlatformShell(shellPath, cwd, cols, rows)
}

func resolveUnixShell(preferSh bool) (string, error) {
	if preferSh {
		if shPath, err := exec.LookPath("sh"); err == nil {
			return shPath, nil
		}
	}
	if envShell := os.Getenv("SHELL"); envShell != "" {
		if p, err := exec.LookPath(envShell); err == nil {
			return p, nil
		}
	}
	for _, candidate := range []string{"bash", "zsh", "sh"} {
		if p, err := exec.LookPath(candidate); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no shell executable found")
}

func startUnixPiped(shellPath, cwd string) (PTYSession, error) {
	cmd := exec.Command(shellPath)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	pipeR, pipeW := io.Pipe()
	go func() {
		defer pipeW.Close()
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = io.Copy(pipeW, stdout)
		}()
		go func() {
			defer wg.Done()
			_, _ = io.Copy(pipeW, stderr)
		}()
		wg.Wait()
	}()

	if err := cmd.Start(); err != nil {
		_ = pipeW.Close()
		_ = pipeR.Close()
		return nil, err
	}

	return &unixPipedPTY{
		cmd:    cmd,
		stdin:  stdin,
		stdout: pipeR,
	}, nil
}
