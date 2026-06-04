package secrets

import (
	"errors"
	"reflect"
	"testing"
)

func TestLookupUsesNamespacedService(t *testing.T) {
	var gotName string
	var gotArgs []string
	mgr := New("demo").WithRunner(func(name string, args []string, stdin string) (string, error) {
		gotName = name
		gotArgs = append([]string(nil), args...)
		return " secret \n", nil
	})

	value, err := mgr.Lookup("demo-apikey")
	if err != nil {
		t.Fatalf("Lookup() error = %v", err)
	}
	if value != "secret" {
		t.Fatalf("Lookup() = %q", value)
	}
	if gotName != "secret-tool" {
		t.Fatalf("runner name = %q", gotName)
	}
	want := []string{"lookup", "service", "tui-demo", "key", "demo-apikey"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("runner args = %#v, want %#v", gotArgs, want)
	}
}

func TestNewServiceUsesExactServiceName(t *testing.T) {
	mgr := NewService("legacy-demo")
	if got := mgr.Service(); got != "legacy-demo" {
		t.Fatalf("Service() = %q", got)
	}
}

func TestStoreUsesLabelAndValue(t *testing.T) {
	var gotArgs []string
	var gotStdin string
	mgr := New("demo").WithRunner(func(name string, args []string, stdin string) (string, error) {
		gotArgs = append([]string(nil), args...)
		gotStdin = stdin
		return "", nil
	})

	if err := mgr.StoreAPIKey("demo", "abc123"); err != nil {
		t.Fatalf("StoreAPIKey() error = %v", err)
	}
	if gotStdin != "abc123" {
		t.Fatalf("stdin = %q", gotStdin)
	}
	want := []string{"store", "--label", "tui-demo demo-apikey", "service", "tui-demo", "key", "demo-apikey"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("runner args = %#v, want %#v", gotArgs, want)
	}
}

func TestUsernamePasswordUsesPairedKeys(t *testing.T) {
	keys := map[string]string{
		"account-username": "alice",
		"account-password": "secret",
	}
	mgr := New("lazytx").WithRunner(func(name string, args []string, stdin string) (string, error) {
		return keys[args[len(args)-1]], nil
	})

	user, pass, err := mgr.UsernamePassword("account")
	if err != nil {
		t.Fatalf("UsernamePassword() error = %v", err)
	}
	if user != "alice" || pass != "secret" {
		t.Fatalf("UsernamePassword() = %q, %q", user, pass)
	}
}

func TestCopyTransfersOneKey(t *testing.T) {
	var storedKey string
	var storedValue string
	from := New("old").WithRunner(func(name string, args []string, stdin string) (string, error) {
		return "copied", nil
	})
	to := New("new").WithRunner(func(name string, args []string, stdin string) (string, error) {
		storedKey = args[len(args)-1]
		storedValue = stdin
		return "", nil
	})

	if err := Copy(from, to, "demo-apikey"); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}
	if storedKey != "demo-apikey" || storedValue != "copied" {
		t.Fatalf("stored = %q, %q", storedKey, storedValue)
	}
}

func TestLookupWrapsRunnerError(t *testing.T) {
	mgr := New("demo").WithRunner(func(name string, args []string, stdin string) (string, error) {
		return "", errors.New("boom")
	})

	_, err := mgr.Lookup("demo-apikey")
	if err == nil {
		t.Fatal("Lookup() error = nil")
	}
	if got := err.Error(); got == "boom" {
		t.Fatalf("Lookup() error not wrapped: %q", got)
	}
}
