//go:build windows

package ssh

import (
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

type RestoreTermCap func()

// Set output attributes
func initOutFd(fd uintptr) (uint32, bool) {
	var oldOutputAttr uint32
  outFd := windows.Handle(fd)
  if !term.IsTerminal(int(fd)) {
		goto onFailed
  }
	if err := windows.GetConsoleMode(outFd, &oldOutputAttr); err != nil {
		goto onFailed
	}

	if err := windows.SetConsoleMode(outFd, oldOutputAttr | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
		goto onFailed
	}

  return oldOutputAttr, true

  onFailed:
  return 0, false
}

func InitTermCap() RestoreTermCap {
  stdOutFd, stdErrFd := os.Stdout.Fd(), os.Stderr.Fd()

  stdOutOldAttrs, stdOutNeedsToBeRestored := initOutFd(stdOutFd)
  stdErrOldAttrs, stdErrNeedsToBeRestored := initOutFd(stdErrFd)
  return func() {
    if stdOutNeedsToBeRestored {
      windows.SetConsoleMode(windows.Handle(stdOutFd), stdOutOldAttrs)
    }
    if stdErrNeedsToBeRestored {
      windows.SetConsoleMode(windows.Handle(stdErrFd), stdErrOldAttrs)
    }
  }
}
