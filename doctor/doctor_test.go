package doctor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatAndFailures(t *testing.T) {
	checks := []Check{
		OK("config", "/tmp/app/config.toml"),
		Fail("credentials", "lookup", errors.New("missing")),
	}
	got := Format(checks)
	if !strings.Contains(got, "config: ok") || !strings.Contains(got, "credentials: fail") {
		t.Fatalf("Format = %q", got)
	}
	if !HasFailures(checks) {
		t.Fatal("expected failures")
	}
	if ErrorIfFailures(checks) == nil {
		t.Fatal("expected error for failures")
	}
}

func TestFileAndDirChecks(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "config.toml")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := FileExists("file", file); got.Status != StatusOK {
		t.Fatalf("FileExists status = %s err=%v", got.Status, got.Err)
	}
	if got := DirExists("dir", tmp); got.Status != StatusOK {
		t.Fatalf("DirExists status = %s err=%v", got.Status, got.Err)
	}
	if got := FileExists("missing", filepath.Join(tmp, "missing")); got.Status != StatusFail {
		t.Fatalf("missing file status = %s, want fail", got.Status)
	}
}

func TestCredential(t *testing.T) {
	if got := Credential("secret", func() error { return nil }); got.Status != StatusOK {
		t.Fatalf("credential ok status = %s", got.Status)
	}
	if got := Credential("secret", func() error { return errors.New("no keyring") }); got.Status != StatusFail {
		t.Fatalf("credential fail status = %s", got.Status)
	}
}
