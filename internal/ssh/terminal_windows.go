//go:build windows

package ssh

import (
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/windows"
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


// Put terminal in raw mode so keystrokes, Ctrl+C, and Tab pass directly to Cloud sshd
func termSetCap() (termRestoreCap, error) {
	// Set input attributes
	stdInFd := int(os.Stdin.Fd())
	stdOutFd := windows.Handle(os.Stdout.Fd())
	oldInputState, err := term.MakeRaw(stdInFd)
	if err != nil {
		return nil, err
	}

	// Set output attributes
	var oldOutputAttr uint32
	if err = windows.GetConsoleMode(stdOutFd, &oldOutputAttr); err != nil {
		goto onFailed
	}

	if err := windows.SetConsoleMode(stdOutFd, oldOutputAttr | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
		goto onFailed
	}

	return func() {
		term.Restore(stdInFd, oldInputState)
		windows.SetConsoleMode(stdOutFd, oldOutputAttr)
	}, nil

	onFailed:
	term.Restore(stdInFd, oldInputState)
	return nil, err
}
