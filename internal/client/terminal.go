package client

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// Terminal handles raw mode and window size.
type Terminal struct {
	fd       int
	oldState *term.State
}

// NewTerminal creates a terminal handler for stdin.
func NewTerminal() *Terminal {
	return &Terminal{
		fd: int(os.Stdin.Fd()),
	}
}

// MakeRaw puts the terminal in raw mode.
func (t *Terminal) MakeRaw() error {
	oldState, err := term.MakeRaw(t.fd)
	if err != nil {
		return err
	}
	t.oldState = oldState
	return nil
}

// Restore restores the terminal to its original state.
func (t *Terminal) Restore() {
	if t.oldState != nil {
		term.Restore(t.fd, t.oldState)
	}
}

// GetSize returns the current terminal size.
func (t *Terminal) GetSize() (cols, rows uint16, err error) {
	width, height, err := term.GetSize(t.fd)
	if err != nil {
		return 0, 0, err
	}
	return uint16(width), uint16(height), nil
}

// WatchResize returns a channel that receives signals on window resize.
func (t *Terminal) WatchResize() chan os.Signal {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	return ch
}

// StopWatchResize stops watching for resize signals.
func (t *Terminal) StopWatchResize(ch chan os.Signal) {
	signal.Stop(ch)
}
