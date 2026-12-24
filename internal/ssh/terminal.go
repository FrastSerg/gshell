package ssh

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)


type termRestoreCap func()

func sessionEnvVars(session *ssh.Session) error {
	var envVarList = [...]string{ "LANG", "LC_ADDRESS", "LC_ALL", "LC_IDENTIFICATION", "LC_MEASUREMENT", "LC_MONETARY", "LC_NAME", "LC_NUMERIC", "LC_PAPER", "LC_TELEPHONE", "LC_TIME" , "TZ" }
	for _, varName := range envVarList {
		if val := os.Getenv(varName); val != "" {
			if err := session.Setenv(varName, val); err != nil && false {
				// Most often, an error occurs here if the server fails to accept the variable. This is because the `AcceptEnv` directive in the server's
				// sshd configuration file (located at `/etc/ssh/sshd_config` and/or user config file `~/.ssh/config`) may not include `TZ`. While many
				// variables—such as `LANG` or those starting with `LC_*`—are allowed by default, `TZ` is frequently left out—a deliberate choice to
				// prevent different users from seeing different times on the same server. If a client attempts to send the `TZ` variable but the server
				// ignores it, an error arises.
				println( "SetEnv('", varName, "', '", val, "') failed" )
			}
		}
	}
	return nil
}

// ssh.Session nil if error;
// restoreTermCap A function needs to be called on terminal close to restore terminal capability settings
//
func initTermCap(client *ssh.Client) (*ssh.Session, termRestoreCap, error) {
	stdInFd, stdOutFd := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	var restoreRawState func()
	session, err := client.NewSession();
	if err != nil {
		return nil, nil, err
	}

	if err = sessionEnvVars(session); err != nil {
		goto failedOnTermInit // TODO: It is impossible now, see comments in sessionEnvVars()
	}

	if !(term.IsTerminal(stdInFd)) && term.IsTerminal(stdOutFd)  && term.IsTerminal(int(os.Stderr.Fd())) {
		goto dumbSession
	}

	// Put terminal in raw mode so keystrokes, Ctrl+C, and Tab pass directly to Cloud Shell
	if restoreRawState, err = termSetCap(); err != nil {
		goto failedOnTermInit
	}

	{
		// TermInfo value
		termType := os.Getenv("TERM")
		if termType == "" {
			termType = termTypeDefault
		}

		// Default terminal window dimensions
		width, height := 0, 0
		if width, height, err = term.GetSize(stdOutFd); err != nil {
			goto failedOnTermInit
		}

		// Configure requirements for pseudo-terminal on Cloud Shell side
		modes := ssh.TerminalModes {
			// Descriptions for each flag look at https://man7.org/linux/man-pages/man3/termios.3.html
			ssh.ECHO:          1,
			// On the server side
			// - Does not affect actual SSH connection speed: data is transmitted via TCP rather than through a fixed-rate port; instead,
			//   this value influences PTY settings (termios—analogous to `cfsetispeed`) for compatibility purposes.
			// - Supported values: most UNIX systems accept only standard baud rates (e.g., 14400, 28800, 38400, 57600, 115200); the
			//   server handles unsupported or unknown opcodes according to its control standard.
			// ssh.TTY_OP_ISPEED: 115200, // Typical value used for High-speed UART, or
			// ssh.TTY_OP_OSPEED: 115200, // ethernet connections
		}

		if err = session.RequestPty(termType, height, width, modes); err != nil {
			goto failedOnTermInit
		}

		session.Stdin  = os.Stdin
		session.Stdout = os.Stdout
		session.Stderr = os.Stderr

		stopNotify := notifyResize(session, stdOutFd)

		return session, func() {
			stopNotify()
			restoreRawState()
		}, nil
	}

	dumbSession: {
		if err = session.Setenv("TERM", "dumb"); err != nil {
			goto failedOnTermInit
		}
		return session, func(){}, nil
	}

	failedOnTermInit: {
		if restoreRawState != nil {
			restoreRawState()
		}
		session.Close()
		return nil, nil, err
	}
}

// InteractiveSession allocates a pseudo-terminal (PTY) and connects standard I/O
func InteractiveSession(client *ssh.Client, project string) error {

	session, restoreTermSettings, err := initTermCap(client)
	if err != nil {
		return err
	}

	defer session.Close()

	if restoreTermSettings != nil {
		defer restoreTermSettings()
	}

	// Start the remote interactive shell. If a project is selected, pass it the
	// same way gcloud does so Cloud Shell configures gcloud for the session.
	if project != "" {
		err = session.Setenv("DEVSHELL_PROJECT_ID", project)
		if err != nil {
			return fmt.Errorf("failed to set DEVSHELL_PROJECT_ID variable: '%w'", err)
		}
	}

	err = session.Shell()
	if err != nil {
		return fmt.Errorf("failed to start shell: %w", err)
	}

	if err := session.Wait(); err != nil {
		// Exit status is normal on shell exit, ignore ExitMissingError
		if err != io.EOF {
			return err
		}
	}

	return nil
}
