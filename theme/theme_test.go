package theme

import (
	"strings"
	"testing"
)

func TestGetThemeFallbacksToDark(t *testing.T) {
	theme := Get("unknown")
	if theme.Name != "dark" {
		t.Fatalf("theme.Name = %q, want dark", theme.Name)
	}
}

func TestGetThemeNames(t *testing.T) {
	for _, name := range []string{"dark", "light", "nord", "NORD"} {
		theme := Get(name)
		if theme.Name == "" {
			t.Fatalf("theme for %q has empty name", name)
		}
		styles := theme.Styles()
		if styles.Header.Render("x") == "" {
			t.Fatalf("theme %q produced empty header rendering", name)
		}
	}
}

func TestCurrentUsesEnvironment(t *testing.T) {
	t.Setenv(envName, "light")
	if Current().Name != "light" {
		t.Fatalf("Current().Name = %q, want light", Current().Name)
	}

	t.Setenv(envName, "nord")
	if Current().Name != "nord" {
		t.Fatalf("Current().Name = %q, want nord", Current().Name)
	}
}

func TestThemesUseDistinctVisiblePalettes(t *testing.T) {
	seen := make(map[string]string)
	for _, name := range []string{"dark", "light", "nord"} {
		theme := Get(name)
		signature := strings.Join([]string{
			theme.Colors.HeaderFG,
			theme.Colors.AccentBG,
			theme.Colors.SelectedBG,
			theme.Colors.BorderFG,
		}, "/")
		if previous, exists := seen[signature]; exists {
			t.Fatalf("theme %q reuses visible palette signature from %q", theme.Name, previous)
		}
		seen[signature] = theme.Name
	}
}