package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// Paths holds the standard XDG-aware filesystem locations for one app.
type Paths struct {
	AppName string
}

// New returns a Paths helper for the given application name.
func New(appName string) Paths {
	return Paths{AppName: appName}
}

// ConfigDir returns the app config directory, respecting XDG_CONFIG_HOME.
func (p Paths) ConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, p.AppName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", p.AppName)
}

// ConfigFile returns a file inside the config directory.
func (p Paths) ConfigFile(name string) string {
	return filepath.Join(p.ConfigDir(), name)
}

// StateDir returns the app state directory, respecting XDG_STATE_HOME.
func (p Paths) StateDir() string {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, p.AppName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", p.AppName)
}

// StateFile returns a file inside the state directory.
func (p Paths) StateFile(name string) string {
	return filepath.Join(p.StateDir(), name)
}

// DataDir returns the app data directory, respecting XDG_DATA_HOME.
func (p Paths) DataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, p.AppName)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", p.AppName)
}

// DataFile returns a file inside the data directory.
func (p Paths) DataFile(name string) string {
	return filepath.Join(p.DataDir(), name)
}

// RuntimeFile returns a file path in XDG_RUNTIME_DIR, with a tempdir fallback.
func (p Paths) RuntimeFile(name string) string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, name)
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("%s-%d-%s", p.AppName, os.Getuid(), name))
}

// EnsureDirs creates the named directory tiers if they do not already exist.
func (p Paths) EnsureDirs(includeState, includeData bool) error {
	dirs := []string{p.ConfigDir()}
	if includeState {
		dirs = append(dirs, p.StateDir())
	}
	if includeData {
		dirs = append(dirs, p.DataDir())
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return nil
}
