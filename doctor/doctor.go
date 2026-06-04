package doctor

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Status string

const (
	StatusOK   Status = "ok"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

type Check struct {
	Name   string
	Detail string
	Status Status
	Err    error
}

func OK(name, detail string) Check {
	return Check{Name: name, Detail: detail, Status: StatusOK}
}

func Warn(name, detail string, err error) Check {
	return Check{Name: name, Detail: detail, Status: StatusWarn, Err: err}
}

func Fail(name, detail string, err error) Check {
	return Check{Name: name, Detail: detail, Status: StatusFail, Err: err}
}

func (c Check) String() string {
	status := string(c.Status)
	if status == "" {
		status = string(StatusOK)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", c.Name, status)
	if c.Detail != "" {
		fmt.Fprintf(&b, " (%s)", c.Detail)
	}
	if c.Err != nil {
		fmt.Fprintf(&b, ": %s", c.Err)
	}
	return b.String()
}

func Format(checks []Check) string {
	lines := make([]string, 0, len(checks))
	for _, check := range checks {
		lines = append(lines, check.String())
	}
	return strings.Join(lines, "\n")
}

func HasFailures(checks []Check) bool {
	for _, check := range checks {
		if check.Status == StatusFail {
			return true
		}
	}
	return false
}

func ErrorIfFailures(checks []Check) error {
	if !HasFailures(checks) {
		return nil
	}
	return fmt.Errorf("doctor found failing checks")
}

func FileExists(name, path string) Check {
	info, err := os.Stat(path)
	if err != nil {
		return Fail(name, path, err)
	}
	if info.IsDir() {
		return Fail(name, path, fmt.Errorf("is a directory"))
	}
	return OK(name, path)
}

func DirExists(name, path string) Check {
	info, err := os.Stat(path)
	if err != nil {
		return Fail(name, path, err)
	}
	if !info.IsDir() {
		return Fail(name, path, fmt.Errorf("is not a directory"))
	}
	return OK(name, path)
}

func Executable(name, command string) Check {
	path, err := exec.LookPath(command)
	if err != nil {
		return Fail(name, command, err)
	}
	return OK(name, path)
}

func Credential(name string, lookup func() error) Check {
	if err := lookup(); err != nil {
		return Fail(name, "credential lookup", err)
	}
	return OK(name, "found")
}

func HTTP(name, url string, timeout time.Duration) Check {
	client := http.Client{Timeout: timeout}
	resp, err := client.Head(url)
	if err != nil {
		return Fail(name, url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return Fail(name, url, fmt.Errorf("HTTP %d", resp.StatusCode))
	}
	return OK(name, fmt.Sprintf("%s HTTP %d", url, resp.StatusCode))
}
