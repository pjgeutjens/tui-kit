package paths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigStateAndDataDirsRespectXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config-home")
	t.Setenv("XDG_STATE_HOME", "/tmp/state-home")
	t.Setenv("XDG_DATA_HOME", "/tmp/data-home")

	p := New("demo")

	if got := p.ConfigDir(); got != "/tmp/config-home/demo" {
		t.Fatalf("ConfigDir() = %q", got)
	}
	if got := p.StateDir(); got != "/tmp/state-home/demo" {
		t.Fatalf("StateDir() = %q", got)
	}
	if got := p.DataDir(); got != "/tmp/data-home/demo" {
		t.Fatalf("DataDir() = %q", got)
	}
}

func TestRuntimeFileFallbackIncludesAppAndUID(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")

	p := New("demo")
	got := p.RuntimeFile("app.sock")

	if !strings.HasPrefix(got, os.TempDir()) {
		t.Fatalf("RuntimeFile() = %q, want tempdir prefix", got)
	}
	if !strings.HasSuffix(got, "app.sock") {
		t.Fatalf("RuntimeFile() = %q, want file suffix", got)
	}
	if !strings.Contains(got, "demo-") {
		t.Fatalf("RuntimeFile() = %q, want app name in fallback", got)
	}
}

func TestEnsureDirsCreatesConfiguredTiers(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))

	p := New("demo")
	if err := p.EnsureDirs(true, true); err != nil {
		t.Fatalf("EnsureDirs() error = %v", err)
	}

	for _, dir := range []string{p.ConfigDir(), p.StateDir(), p.DataDir()} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("Stat(%q) error = %v", dir, err)
		}
		if !info.IsDir() {
			t.Fatalf("%q is not a directory", dir)
		}
	}
}
