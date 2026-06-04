package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LoadOrCreate reads a config file, or writes and returns the provided default
// value when the file does not exist yet.
func LoadOrCreate[T any](path string, defaultValue T, writeDefault func(T) error, parse func(string) (T, error)) (T, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := writeDefault(defaultValue); err != nil {
			return defaultValue, fmt.Errorf("write default config: %w", err)
		}
		return defaultValue, nil
	}
	if err != nil {
		var zero T
		return zero, fmt.Errorf("read %s: %w", path, err)
	}

	value, err := parse(string(data))
	if err != nil {
		var zero T
		return zero, fmt.Errorf("parse %s: %w", path, err)
	}
	return value, nil
}

// WriteStringAtomic writes a text file by replacing the target with a temp file
// created in the same directory.
func WriteStringAtomic(path, body string, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// StringOverride returns the current value unless the named environment
// variable is set to a non-empty trimmed string.
func StringOverride(current, envName string) string {
	if value := strings.TrimSpace(os.Getenv(envName)); value != "" {
		return value
	}
	return current
}

// IntOverride returns the current value unless the named environment variable
// is set, in which case it must parse as an integer.
func IntOverride(current int, envName string) (int, error) {
	value := strings.TrimSpace(os.Getenv(envName))
	if value == "" {
		return current, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return current, fmt.Errorf("parse %s: %w", envName, err)
	}
	return parsed, nil
}

// FloatOverride returns the current value unless the named environment
// variable is set, in which case it must parse as a float.
func FloatOverride(current float64, envName string) (float64, error) {
	value := strings.TrimSpace(os.Getenv(envName))
	if value == "" {
		return current, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return current, fmt.Errorf("parse %s: %w", envName, err)
	}
	return parsed, nil
}
