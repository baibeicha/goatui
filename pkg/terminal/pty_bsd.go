//go:build unix && !linux

package terminal

// startPlatformShell provides a CGO-free piped shell fallback on BSD/Darwin platforms.
func startPlatformShell(shellPath, cwd string, cols, rows int) (PTYSession, error) {
	return startUnixPiped(shellPath, cwd)
}
