package daemon

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"mkm.pub/bgme/internal/paths"
	"mkm.pub/bgme/internal/session"
)

// Daemon is the main background process.
type Daemon struct {
	server  *Server
	pidFile string
}

// Run starts the daemon and blocks until shutdown.
func Run() error {
	// Get socket path
	sockPath, err := paths.ControlSocket()
	if err != nil {
		return fmt.Errorf("get socket path: %w", err)
	}

	// Remove stale socket
	os.Remove(sockPath)

	// Create listener
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	// Set socket permissions
	if err := os.Chmod(sockPath, 0700); err != nil {
		return fmt.Errorf("chmod socket: %w", err)
	}

	// Write pid file
	pidPath, err := paths.PidFile()
	if err != nil {
		return fmt.Errorf("get pid path: %w", err)
	}
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		return fmt.Errorf("write pid file: %w", err)
	}
	defer os.Remove(pidPath)

	// Create session manager and server
	manager := session.NewManager()
	server := NewServer(listener, manager)

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sigCh
		fmt.Fprintln(os.Stderr, "bgme: shutting down")
		server.Close()
	}()

	fmt.Fprintf(os.Stderr, "bgme: daemon started (pid %d, socket %s)\n", os.Getpid(), sockPath)
	server.Serve()
	return nil
}

// IsRunning checks if a daemon is already running.
func IsRunning() (bool, int, error) {
	pidPath, err := paths.PidFile()
	if err != nil {
		return false, 0, err
	}

	data, err := os.ReadFile(pidPath)
	if os.IsNotExist(err) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}

	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return false, 0, nil
	}

	// Check if process is running
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false, 0, nil
	}

	// Signal 0 checks if process exists
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		// Process doesn't exist, clean up stale files
		os.Remove(pidPath)
		sockPath, _ := paths.ControlSocket()
		os.Remove(sockPath)
		return false, 0, nil
	}

	return true, pid, nil
}

// Kill stops a running daemon by sending SIGTERM.
func Kill() error {
	running, pid, err := IsRunning()
	if err != nil {
		return fmt.Errorf("check daemon status: %w", err)
	}
	if !running {
		return fmt.Errorf("daemon not running")
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find process: %w", err)
	}

	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("send SIGTERM: %w", err)
	}

	return nil
}
