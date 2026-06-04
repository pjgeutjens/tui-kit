package theme

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const envName = "TUI_THEME"

type Colors struct {
	HeaderFG   string
	KeyFG      string
	DimFG      string
	ErrorFG    string
	SuccessFG  string
	PositiveFG string
	NegativeFG string
	NeutralFG  string
	WarningFG  string
	AccentFG   string
	AccentBG   string
	AccentOffFG string
	LabelFG    string
	BorderFG   string
	RatingFG   string
	FilterFG   string
	ActiveFG   string
	ProgressFG string
	SelectedFG string
	SelectedBG string
	SelectedMutedFG string
}

type Theme struct {
	Name   string
	Colors Colors
}

type Styles struct {
	Header     lipgloss.Style
	Key        lipgloss.Style
	Dim        lipgloss.Style
	Error      lipgloss.Style
	Success    lipgloss.Style
	Positive   lipgloss.Style
	Negative   lipgloss.Style
	Neutral    lipgloss.Style
	Warning    lipgloss.Style
	Label      lipgloss.Style
	Border     lipgloss.Style
	Rating     lipgloss.Style
	Filter     lipgloss.Style
	Active     lipgloss.Style
	Progress   lipgloss.Style
	Selected   lipgloss.Style
	SelectedMuted lipgloss.Style
	TabOn      lipgloss.Style
	TabOff     lipgloss.Style
	TableHeader lipgloss.Style
	Accent     lipgloss.Style
}

func Current() Theme {
	return Get(os.Getenv(envName))
}

func Get(name string) Theme {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "light":
		return lightTheme()
	case "nord":
		return nordTheme()
	default:
		return darkTheme()
	}
}

func (t Theme) Styles() Styles {
	colors := t.Colors
	return Styles{
		Header:        lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colors.HeaderFG)),
		Key:           lipgloss.NewStyle().Foreground(lipgloss.Color(colors.KeyFG)),
		Dim:           lipgloss.NewStyle().Foreground(lipgloss.Color(colors.DimFG)),
		Error:         lipgloss.NewStyle().Foreground(lipgloss.Color(colors.ErrorFG)),
		Success:       lipgloss.NewStyle().Foreground(lipgloss.Color(colors.SuccessFG)),
		Positive:      lipgloss.NewStyle().Foreground(lipgloss.Color(colors.PositiveFG)),
		Negative:      lipgloss.NewStyle().Foreground(lipgloss.Color(colors.NegativeFG)),
		Neutral:       lipgloss.NewStyle().Foreground(lipgloss.Color(colors.NeutralFG)),
		Warning:       lipgloss.NewStyle().Foreground(lipgloss.Color(colors.WarningFG)),
		Label:         lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colors.LabelFG)),
		Border:        lipgloss.NewStyle().Foreground(lipgloss.Color(colors.BorderFG)),
		Rating:        lipgloss.NewStyle().Foreground(lipgloss.Color(colors.RatingFG)),
		Filter:        lipgloss.NewStyle().Foreground(lipgloss.Color(colors.FilterFG)),
		Active:        lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colors.ActiveFG)),
		Progress:      lipgloss.NewStyle().Foreground(lipgloss.Color(colors.ProgressFG)),
		Selected:      lipgloss.NewStyle().Foreground(lipgloss.Color(colors.SelectedFG)).Background(lipgloss.Color(colors.SelectedBG)),
		SelectedMuted: lipgloss.NewStyle().Foreground(lipgloss.Color(colors.SelectedMutedFG)).Background(lipgloss.Color(colors.SelectedBG)),
		TabOn:         lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colors.AccentFG)).Background(lipgloss.Color(colors.AccentBG)).Padding(0, 1),
		TabOff:        lipgloss.NewStyle().Foreground(lipgloss.Color(colors.AccentOffFG)).Padding(0, 1),
		TableHeader:   lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.Color(colors.AccentBG)),
		Accent:        lipgloss.NewStyle().Foreground(lipgloss.Color(colors.AccentBG)),
	}
}

func darkTheme() Theme {
	return Theme{
		Name: "dark",
		Colors: Colors{
			HeaderFG: "12", KeyFG: "6", DimFG: "8", ErrorFG: "9", SuccessFG: "10",
			PositiveFG: "2", NegativeFG: "1", NeutralFG: "8", WarningFG: "11",
			AccentFG: "15", AccentBG: "4", AccentOffFG: "7", LabelFG: "5", BorderFG: "8",
			RatingFG: "11", FilterFG: "13", ActiveFG: "15", ProgressFG: "12",
			SelectedFG: "15", SelectedBG: "4", SelectedMutedFG: "15",
		},
	}
}

func lightTheme() Theme {
	return Theme{
		Name: "light",
		Colors: Colors{
			HeaderFG: "18", KeyFG: "24", DimFG: "242", ErrorFG: "160", SuccessFG: "28",
			PositiveFG: "28", NegativeFG: "124", NeutralFG: "240", WarningFG: "130",
			AccentFG: "255", AccentBG: "24", AccentOffFG: "238", LabelFG: "60", BorderFG: "246",
			RatingFG: "136", FilterFG: "61", ActiveFG: "24", ProgressFG: "24",
			SelectedFG: "16", SelectedBG: "153", SelectedMutedFG: "238",
		},
	}
}

func nordTheme() Theme {
	return Theme{
		Name: "nord",
		Colors: Colors{
			HeaderFG: "110", KeyFG: "109", DimFG: "245", ErrorFG: "174", SuccessFG: "108",
			PositiveFG: "108", NegativeFG: "174", NeutralFG: "245", WarningFG: "179",
			AccentFG: "255", AccentBG: "67", AccentOffFG: "146", LabelFG: "139", BorderFG: "239",
			RatingFG: "179", FilterFG: "110", ActiveFG: "110", ProgressFG: "110",
			SelectedFG: "255", SelectedBG: "60", SelectedMutedFG: "189",
		},
	}
}