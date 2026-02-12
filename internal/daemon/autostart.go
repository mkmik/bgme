package daemon

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	"mkm.pub/bgme/internal/paths"
)

// EnsureRunning starts the daemon if it's not already running.
// Returns nil if the daemon is running (or was successfully started).
func EnsureRunning() error {
	running, _, err := IsRunning()
	if err != nil {
		return err
	}
	if running {
		return nil
	}

	return startDaemon()
}

func startDaemon() error {
	// Get the path to this executable
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable: %w", err)
	}

	// Fork a new daemon process
	cmd := exec.Command(exe, "daemon")
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	// Detach from parent
	// No special attributes needed, just detach stdin/stdout/stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}

	// Wait for daemon to be ready
	sockPath, err := paths.ControlSocket()
	if err != nil {
		return err
	}

	for i := 0; i < 50; i++ { // 5 seconds max
		conn, err := net.Dial("unix", sockPath)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("daemon did not start in time")
}
