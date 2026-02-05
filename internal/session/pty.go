package session

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// StartPty starts a command with a pseudo-terminal.
func BadStartPty(cmd *exec.Cmd, cols, rows uint16) (*os.File, error) {
	size := &pty.Winsize{
		Cols: cols,
		Rows: rows,
	}
	return pty.StartWithSize(cmd, size)
}

func StartPty(cmd *exec.Cmd, cols, rows uint16) (*os.File, error) {
	ptmx, tty, err := pty.Open()
	if err != nil {
		return nil, err
	}
	// Set initial size on the master (or use pty.Setsize on ptmx)
	_ = pty.Setsize(ptmx, &pty.Winsize{Cols: cols, Rows: rows})

	// Attach the slave side to the child.
	cmd.Stdin = tty
	cmd.Stdout = tty
	cmd.Stderr = tty

	// Start using os/exec (may use posix_spawn on darwin)
	if err := cmd.Start(); err != nil {
		_ = ptmx.Close()
		_ = tty.Close()
		return nil, err
	}

	_ = tty.Close() // parent keeps master
	return ptmx, nil
}

// ResizePty sets the window size of a pty.
func ResizePty(ptmx *os.File, cols, rows uint16) error {
	return pty.Setsize(ptmx, &pty.Winsize{
		Cols: cols,
		Rows: rows,
	})
}
