package ui

import (
	"testing"
	"time"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{name: "unchanged", in: "short", max: 10, want: "short"},
		{name: "truncate", in: "a very long string indeed", max: 10, want: "a very lo…"},
		{name: "single cell", in: "abc", max: 1, want: "…"},
		{name: "non-positive", in: "abc", max: 0, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Truncate(tt.in, tt.max); got != tt.want {
				t.Fatalf("Truncate(%q, %d) = %q, want %q", tt.in, tt.max, got, tt.want)
			}
		})
	}
}

func TestCenteredRange(t *testing.T) {
	tests := []struct {
		name       string
		cursor     int
		total      int
		maxVisible int
		minVisible int
		want       Range
	}{
		{name: "small list", cursor: 0, total: 5, maxVisible: 12, minVisible: 5, want: Range{Start: 0, End: 5}},
		{name: "middle", cursor: 20, total: 50, maxVisible: 12, minVisible: 5, want: Range{Start: 14, End: 26}},
		{name: "near end", cursor: 49, total: 50, maxVisible: 12, minVisible: 5, want: Range{Start: 38, End: 50}},
		{name: "clamp min visible", cursor: 4, total: 20, maxVisible: 2, minVisible: 5, want: Range{Start: 2, End: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CenteredRange(tt.cursor, tt.total, tt.maxVisible, tt.minVisible); got != tt.want {
				t.Fatalf("CenteredRange(%d, %d, %d, %d) = %+v, want %+v", tt.cursor, tt.total, tt.maxVisible, tt.minVisible, got, tt.want)
			}
		})
	}
}

func TestKeyHints(t *testing.T) {
	got := KeyHints(80, func(s ...string) string { return "[" + s[0] + "]" }, Key("j/k", "move"), Key("q", "quit"))
	want := "[j/k] move  [q] quit"
	if got != want {
		t.Fatalf("KeyHints() = %q, want %q", got, want)
	}
}

func TestKeyHintsTruncates(t *testing.T) {
	got := KeyHints(10, func(s ...string) string { return s[0] }, Key("enter", "open item"))
	want := "enter ope…"
	if got != want {
		t.Fatalf("KeyHints() = %q, want %q", got, want)
	}
}

func TestFlashActiveAndClearExpired(t *testing.T) {
	now := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	flash := Flash{Text: "saved", At: now, Hold: 2 * time.Second}
	if !flash.Active(now.Add(time.Second)) {
		t.Fatal("flash should be active")
	}
	flash.ClearExpired(now.Add(3 * time.Second))
	if flash.Text != "" {
		t.Fatalf("flash text = %q, want cleared", flash.Text)
	}
}
