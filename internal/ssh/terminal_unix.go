//go:build !windows

package ssh

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

const termTypeDefault = "xterm-256color"

// notifyResize subscribes ch to terminal resize signals.
// return unsubscribe function
func notifyResize(session *ssh.Session, stdOutFd int) func() {
	ch := make(chan os.Signal, 10)
	signal.Notify(ch, syscall.SIGWINCH)

	go func() {
		for range ch {
			if w, h, err := term.GetSize(stdOutFd); err == nil {
				_ = session.WindowChange(h, w)
			}
		}
	}()

	return func() {
		signal.Stop(ch)
		close(ch)
	}
}
