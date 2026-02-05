package session

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
)

// Session represents a backgrounded terminal session.
type Session struct {
	ID   string
	Name string
	Argv []string
	Pid  int

	mu       sync.Mutex
	cmd      *exec.Cmd
	ptmx     *os.File
	exited   bool
	exitCode int
	exitErr  error
	done     chan struct{}
}

// Start launches the session's command with a pty.
func (s *Session) Start(env []string, cwd string, term string, cols, rows uint16) error {
	if len(s.Argv) == 0 {
		return fmt.Errorf("no command specified")
	}

	s.cmd = exec.Command(s.Argv[0], s.Argv[1:]...)
	s.cmd.Dir = cwd
	s.cmd.Env = env

	// Set TERM if specified
	if term != "" {
		s.cmd.Env = append(s.cmd.Env, "TERM="+term)
	}

	// Start process in its own process group
	s.cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	ptmx, err := StartPty(s.cmd, cols, rows)
	if err != nil {
		return fmt.Errorf("start pty: %w", err)
	}
	s.ptmx = ptmx
	s.Pid = s.cmd.Process.Pid
	s.done = make(chan struct{})

	// Wait for process exit in background
	go s.wait()

	return nil
}

func (s *Session) wait() {
	err := s.cmd.Wait()
	s.mu.Lock()
	s.exited = true
	s.exitErr = err
	if s.cmd.ProcessState != nil {
		s.exitCode = s.cmd.ProcessState.ExitCode()
	}
	s.mu.Unlock()
	close(s.done)
}

// Pty returns the pty master file descriptor.
func (s *Session) Pty() *os.File {
	return s.ptmx
}

// Done returns a channel that closes when the session exits.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

// Running returns true if the session process is still running.
func (s *Session) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.exited
}

// ExitCode returns the exit code, only valid after Done() closes.
func (s *Session) ExitCode() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exitCode
}

// Resize changes the pty window size and sends SIGWINCH to the child.
func (s *Session) Resize(cols, rows uint16) error {
	if err := ResizePty(s.ptmx, cols, rows); err != nil {
		return err
	}
	// Send SIGWINCH to the process group
	pgid, err := syscall.Getpgid(s.Pid)
	if err != nil {
		return nil // Process may have exited
	}
	syscall.Kill(-pgid, syscall.SIGWINCH)
	return nil
}

// Resume sends SIGCONT to the child process group.
func (s *Session) Resume() error {
	pgid, err := syscall.Getpgid(s.Pid)
	if err != nil {
		return nil // Process may have exited
	}
	return syscall.Kill(-pgid, syscall.SIGCONT)
}

// Pause sends SIGSTOP to the child process group.
func (s *Session) Pause() error {
	pgid, err := syscall.Getpgid(s.Pid)
	if err != nil {
		return nil // Process may have exited
	}
	return syscall.Kill(-pgid, syscall.SIGSTOP)
}

// Stop sends a signal to the child process group.
func (s *Session) Stop(signal syscall.Signal) error {
	pgid, err := syscall.Getpgid(s.Pid)
	if err != nil {
		return fmt.Errorf("get pgid: %w", err)
	}
	return syscall.Kill(-pgid, signal)
}

// Close closes the pty master. Call after the process exits.
func (s *Session) Close() error {
	if s.ptmx != nil {
		return s.ptmx.Close()
	}
	return nil
}
