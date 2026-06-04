package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteStringAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := WriteStringAtomic(path, "hello\n", 0o644); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello\n" {
		t.Fatalf("data = %q", string(data))
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %o, want 644", info.Mode().Perm())
	}
}

func TestLoadOrCreateWritesDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	value, err := LoadOrCreate(path, "default", func(v string) error {
		return WriteStringAtomic(path, v, 0o644)
	}, func(s string) (string, error) {
		return strings.TrimSpace(s), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if value != "default" {
		t.Fatalf("value = %q", value)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "default" {
		t.Fatalf("file = %q", string(data))
	}
}

func TestLoadOrCreateParsesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("saved\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	value, err := LoadOrCreate(path, "default", func(v string) error {
		return errors.New("should not write default")
	}, func(s string) (string, error) {
		return strings.TrimSpace(s), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if value != "saved" {
		t.Fatalf("value = %q", value)
	}
}

func TestLoadOrCreateWrapsParseError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("bad"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadOrCreate(path, "default", func(v string) error {
		return nil
	}, func(s string) (string, error) {
		return "", errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "parse ") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("error = %v", err)
	}
}

func TestStringOverrideUsesEnv(t *testing.T) {
	t.Setenv("TEST_STRING_OVERRIDE", "  override-value  ")

	value := StringOverride("current-value", "TEST_STRING_OVERRIDE")
	if value != "override-value" {
		t.Fatalf("value = %q", value)
	}
}

func TestStringOverrideKeepsCurrentWhenEnvUnset(t *testing.T) {
	t.Setenv("TEST_STRING_OVERRIDE", "")

	value := StringOverride("current-value", "TEST_STRING_OVERRIDE")
	if value != "current-value" {
		t.Fatalf("value = %q", value)
	}
}

func TestIntOverrideUsesEnv(t *testing.T) {
	t.Setenv("TEST_INT_OVERRIDE", "42")

	value, err := IntOverride(7, "TEST_INT_OVERRIDE")
	if err != nil {
		t.Fatal(err)
	}
	if value != 42 {
		t.Fatalf("value = %d", value)
	}
}

func TestIntOverrideWrapsParseError(t *testing.T) {
	t.Setenv("TEST_INT_OVERRIDE", "forty-two")

	_, err := IntOverride(7, "TEST_INT_OVERRIDE")
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "TEST_INT_OVERRIDE") {
		t.Fatalf("error = %v", err)
	}
}

func TestFloatOverrideUsesEnv(t *testing.T) {
	t.Setenv("TEST_FLOAT_OVERRIDE", "4.5")

	value, err := FloatOverride(1.5, "TEST_FLOAT_OVERRIDE")
	if err != nil {
		t.Fatal(err)
	}
	if value != 4.5 {
		t.Fatalf("value = %v", value)
	}
}

func TestFloatOverrideWrapsParseError(t *testing.T) {
	t.Setenv("TEST_FLOAT_OVERRIDE", "abc")

	_, err := FloatOverride(1.5, "TEST_FLOAT_OVERRIDE")
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !strings.Contains(err.Error(), "TEST_FLOAT_OVERRIDE") {
		t.Fatalf("error = %v", err)
	}
}
