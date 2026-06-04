package secrets

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Runner abstracts command execution so secret-tool integration can be tested.
type Runner func(name string, args []string, stdin string) (string, error)

// Manager reads and writes secrets for a single app namespace.
type Manager struct {
	service string
	runner  Runner
}

// New returns a Linux-first secret manager using secret-tool and a namespaced service.
func New(appName string) Manager {
	return NewService("tui-" + appName)
}

// NewService returns a manager for an explicit keyring service name.
func NewService(service string) Manager {
	return Manager{
		service: service,
		runner:  defaultRunner,
	}
}

// WithRunner replaces the execution backend, primarily for tests.
func (m Manager) WithRunner(runner Runner) Manager {
	m.runner = runner
	return m
}

// Service returns the underlying keyring service name.
func (m Manager) Service() string {
	return m.service
}

// Lookup returns the trimmed secret value for one key.
func (m Manager) Lookup(key string) (string, error) {
	out, err := m.runner("secret-tool", []string{"lookup", "service", m.service, "key", key}, "")
	if err != nil {
		return "", fmt.Errorf("secret-tool lookup %s/%s: %w", m.service, key, err)
	}
	return strings.TrimSpace(out), nil
}

// Store persists one secret value using a predictable label.
func (m Manager) Store(key, value string) error {
	label := fmt.Sprintf("%s %s", m.service, key)
	_, err := m.runner(
		"secret-tool",
		[]string{"store", "--label", label, "service", m.service, "key", key},
		value,
	)
	if err != nil {
		return fmt.Errorf("secret-tool store %s/%s: %w", m.service, key, err)
	}
	return nil
}

// APIKey reads a named API key stored as <name>-apikey.
func (m Manager) APIKey(name string) (string, error) {
	return m.Lookup(name + "-apikey")
}

// StoreAPIKey writes a named API key stored as <name>-apikey.
func (m Manager) StoreAPIKey(name, value string) error {
	return m.Store(name+"-apikey", value)
}

// UsernamePassword reads a paired username/password secret set.
func (m Manager) UsernamePassword(prefix string) (user, pass string, err error) {
	user, err = m.Lookup(prefix + "-username")
	if err != nil {
		return "", "", err
	}
	pass, err = m.Lookup(prefix + "-password")
	if err != nil {
		return "", "", err
	}
	return user, pass, nil
}

// StoreUsernamePassword writes a paired username/password secret set.
func (m Manager) StoreUsernamePassword(prefix, user, pass string) error {
	if err := m.Store(prefix+"-username", user); err != nil {
		return err
	}
	return m.Store(prefix+"-password", pass)
}

func defaultRunner(name string, args []string, stdin string) (string, error) {
	cmd := exec.Command(name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return stdout.String(), nil
}

// Copy is a small helper for migrations between services when needed.
func Copy(from, to Manager, key string) error {
	value, err := from.Lookup(key)
	if err != nil {
		return err
	}
	return to.Store(key, value)
}

// ReadAll is a small test-facing helper for runners that expose io.Reader stdin.
func ReadAll(r io.Reader) string {
	if r == nil {
		return ""
	}
	data, _ := io.ReadAll(r)
	return string(data)
}
