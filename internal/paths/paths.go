package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// RuntimeDir returns the bgme runtime directory, creating it if needed.
// Uses $XDG_RUNTIME_DIR/bgme if available, otherwise /tmp/bgme-$UID.
func RuntimeDir() (string, error) {
	var base string
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		base = xdg
	} else {
		base = fmt.Sprintf("/tmp/bgme-%d", os.Getuid())
	}

	dir := filepath.Join(base, "bgme")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("create runtime dir: %w", err)
	}
	return dir, nil
}

// ControlSocket returns the path to the daemon control socket.
func ControlSocket() (string, error) {
	dir, err := RuntimeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "control.sock"), nil
}

// PidFile returns the path to the daemon pid file.
func PidFile() (string, error) {
	dir, err := RuntimeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "daemon.pid"), nil
}
