package ui

import (
	"fmt"
	"strings"
	"time"
)

// Range describes a visible half-open interval [Start, End).
type Range struct {
	Start int
	End   int
}

// CenteredRange returns a visible slice around the current cursor, keeping the
// cursor near the middle when possible.
func CenteredRange(cursor, total, maxVisible, minVisible int) Range {
	if minVisible < 1 {
		minVisible = 1
	}
	if maxVisible < minVisible {
		maxVisible = minVisible
	}
	if total <= maxVisible {
		return Range{Start: 0, End: total}
	}
	start := cursor - maxVisible/2
	if start < 0 {
		start = 0
	}
	end := start + maxVisible
	if end > total {
		end = total
		start = end - maxVisible
		if start < 0 {
			start = 0
		}
	}
	return Range{Start: start, End: end}
}

// Truncate shortens a string to max characters using a single ellipsis rune.
func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return s[:max-1] + "…"
}

// Hint describes one keybinding label for a footer or modal prompt.
type Hint struct {
	Key   string
	Label string
}

// Key returns a compact keybinding hint.
func Key(key, label string) Hint {
	return Hint{Key: key, Label: label}
}

// KeyHints renders keybinding hints with a caller-owned key style.
func KeyHints(width int, renderKey func(...string) string, hints ...Hint) string {
	parts := make([]string, 0, len(hints))
	for _, hint := range hints {
		if hint.Key == "" {
			continue
		}
		part := renderKey(hint.Key)
		if hint.Label != "" {
			part += " " + hint.Label
		}
		parts = append(parts, part)
	}
	return Truncate(strings.Join(parts, "  "), width)
}

// Flash stores transient success/status text.
type Flash struct {
	Text string
	At   time.Time
	Hold time.Duration
}

// NewFlash returns a transient status helper with the provided hold duration.
func NewFlash(hold time.Duration) Flash {
	return Flash{Hold: hold}
}

// Set updates the transient status text and timestamp.
func (f *Flash) Set(format string, args ...any) {
	f.Text = fmt.Sprintf(format, args...)
	f.At = time.Now()
}

// Active reports whether the flash should still be rendered.
func (f Flash) Active(now time.Time) bool {
	return f.Text != "" && (f.Hold <= 0 || now.Sub(f.At) < f.Hold)
}

// ClearExpired clears text after the hold duration has elapsed.
func (f *Flash) ClearExpired(now time.Time) {
	if f.Text != "" && f.Hold > 0 && now.Sub(f.At) >= f.Hold {
		f.Text = ""
	}
}
