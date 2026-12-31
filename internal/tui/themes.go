package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/aliefe04/colophon/internal/config"
)

type colorPair struct{ light, dark string }

// adaptiveColor chooses the variant that matches the terminal background.
func adaptiveColor(light, dark string) color.Color {
	if terminalDarkBackground {
		return lipgloss.Color(dark)
	}
	return lipgloss.Color(light)
}

func fixedColor(hex string) color.Color {
	return lipgloss.Color(hex)
}

var colorBackground color.Color = adaptiveColor("#FAF8F2", "#171A20")

type themeSpec struct {
	text, muted, faint, selection, background string
	success, error                            string
	accents                                   map[string]string
}

var namedThemes = map[string]themeSpec{
	"nord": {
		text: "#ECEFF4", muted: "#B8C2D1", faint: "#5E6B80", selection: "#434C5E", background: "#2E3440",
		success: "#A3BE8C", error: "#BF616A",
		accents: map[string]string{"blue": "#88C0D0", "green": "#A3BE8C", "amber": "#EBCB8B", "purple": "#B48EAD", "rose": "#BF616A"},
	},
	"gruvbox": {
		text: "#EBDBB2", muted: "#BDAE93", faint: "#665C54", selection: "#3C3836", background: "#282828",
		success: "#B8BB26", error: "#FB4934",
		accents: map[string]string{"blue": "#83A598", "green": "#B8BB26", "amber": "#FABD2F", "purple": "#D3869B", "rose": "#FB4934"},
	},
	"solarized": {
		text: "#93A1A1", muted: "#839496", faint: "#586E75", selection: "#073642", background: "#002B36",
		success: "#859900", error: "#DC322F",
		accents: map[string]string{"blue": "#268BD2", "green": "#859900", "amber": "#B58900", "purple": "#6C71C4", "rose": "#D33682"},
	},
	"dracula": {
		text: "#F8F8F2", muted: "#B0B4C4", faint: "#6272A4", selection: "#44475A", background: "#282A36",
		success: "#50FA7B", error: "#FF5555",
		accents: map[string]string{"blue": "#8BE9FD", "green": "#50FA7B", "amber": "#F1FA8C", "purple": "#BD93F9", "rose": "#FF79C6"},
	},
	"catppuccin": {
		text: "#CDD6F4", muted: "#A6ADC8", faint: "#585B70", selection: "#313244", background: "#1E1E2E",
		success: "#A6E3A1", error: "#F38BA8",
		accents: map[string]string{"blue": "#89B4FA", "green": "#A6E3A1", "amber": "#F9E2AF", "purple": "#CBA6F7", "rose": "#F38BA8"},
	},
	"paper": {
		text: "#1F2328", muted: "#57606A", faint: "#C9D1D9", selection: "#E7EEF6", background: "#FAFAFA",
		success: "#2D6A46", error: "#A3281C",
		accents: map[string]string{"blue": "#245BB3", "green": "#256A45", "amber": "#8A5A0B", "purple": "#7437A3", "rose": "#A6385C"},
	},
}

func applyTheme(p config.Preferences) {
	if spec, ok := namedThemes[p.Theme]; ok {
		colorText = fixedColor(spec.text)
		colorMuted = fixedColor(spec.muted)
		colorFaint = fixedColor(spec.faint)
		colorSelection = fixedColor(spec.selection)
		colorBackground = fixedColor(spec.background)
		colorSuccess = fixedColor(spec.success)
		colorError = fixedColor(spec.error)
		accent := spec.accents[p.Accent]
		if accent == "" {
			accent = spec.accents["blue"]
		}
		colorAccent = fixedColor(accent)
		colorReadText, colorReadDim = colorText, colorMuted
		applyStyles()
		return
	}
	if p.Theme == "terminal" {
		// The terminal theme uses the terminal's own foreground and only ANSI
		// palette indices for emphasis, so it matches any terminal scheme.
		colorText = nil
		colorMuted = fixedColor("8")
		colorFaint = fixedColor("8")
		colorSelection = fixedColor("8")
		colorBackground = nil
		colorSuccess = fixedColor("2")
		colorError = fixedColor("1")
		colorAccent = fixedColor("3")
		colorReadText = nil
		colorReadDim = fixedColor("8")
		applyStyles()
		return
	}
	colorText = adaptiveColor("#22201C", "#EDE7DA")
	colorMuted = adaptiveColor("#6B6459", "#A29A8B")
	colorFaint = adaptiveColor("#C3BAA8", "#4B463E")
	colorSelection = adaptiveColor("#EFE2C4", "#34302A")
	colorBackground = adaptiveColor("#FAF8F2", "#171A20")
	colorSuccess = adaptiveColor("#2D6A46", "#86C79F")
	colorError = adaptiveColor("#A3281C", "#F09A8E")
	switch p.Theme {
	case "dark":
		colorText = fixedColor("#E6E8ED")
		colorMuted = fixedColor("#A0A8B7")
		colorFaint = fixedColor("#455064")
		colorSelection = fixedColor("#29354A")
		colorBackground = fixedColor("#171A20")
	case "light":
		colorText = fixedColor("#20242A")
		colorMuted = fixedColor("#59636F")
		colorFaint = fixedColor("#C6CED8")
		colorSelection = fixedColor("#DDE8F5")
		colorBackground = fixedColor("#FAFBFD")
	case "sepia":
		colorText = fixedColor("#3B3025")
		colorMuted = fixedColor("#766452")
		colorFaint = fixedColor("#C5B79E")
		colorSelection = fixedColor("#E1D1AF")
		colorBackground = fixedColor("#F1E5CA")
	}
	accents := map[string]colorPair{
		"blue": {light: "#245BB3", dark: "#8DB5FA"}, "green": {light: "#256A45", dark: "#80C99D"}, "amber": {light: "#8A5A0B", dark: "#E2A65A"}, "purple": {light: "#7437A3", dark: "#C69BED"}, "rose": {light: "#A6385C", dark: "#EF9DB9"},
	}
	accent := accents[p.Accent]
	colorAccent = adaptiveColor(accent.light, accent.dark)
	if p.Theme == "dark" {
		colorAccent = fixedColor(accent.dark)
		colorSuccess = fixedColor("#86C79F")
		colorError = fixedColor("#F09A8E")
	} else if p.Theme != "auto" {
		colorAccent = fixedColor(accent.light)
		colorSuccess = fixedColor("#2D6A46")
		colorError = fixedColor("#A3281C")
	}
	colorReadText, colorReadDim = colorText, colorMuted
	applyStyles()
}
