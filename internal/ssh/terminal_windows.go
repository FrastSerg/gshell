//go:build windows

package ssh

import (
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

//const termTypeDefault = "ansi"
const termTypeDefault = "xterm-256color"
const termSizePollingInterval = time.Microsecond * 250

// notifyResize is a no-op on Windows, which has no terminal resize signal.
// notifyResize subscribes ch to terminal resize signals.
// return unsubscribe function
func notifyResize(session *ssh.Session, stdOutFd int) func() {
  var closed atomic.Bool

	go func() {
		var w, h int
		for !closed.Load() {
			if wn, hn, err := term.GetSize(stdOutFd); err == nil && (wn != w || hn != h) {
				_ = session.WindowChange(hn, wn)
				w, h = wn, hn
			}
      time.Sleep(termSizePollingInterval)
		}
	}()

	return func() {
    closed.Store(true)
	}
}
