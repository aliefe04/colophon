package tui

import (
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/aliefe04/colophon/internal/config"
)

func TestNamedThemesApplyTheirPalette(t *testing.T) {
	defer snapshotPalette()()
	cases := []struct {
		name, background, text, muted, faint, selection, blue, rose, success, errColor string
	}{
		{"nord", "#2E3440", "#ECEFF4", "#B8C2D1", "#5E6B80", "#434C5E", "#88C0D0", "#BF616A", "#A3BE8C", "#BF616A"},
		{"gruvbox", "#282828", "#EBDBB2", "#BDAE93", "#665C54", "#3C3836", "#83A598", "#FB4934", "#B8BB26", "#FB4934"},
		{"solarized", "#002B36", "#93A1A1", "#839496", "#586E75", "#073642", "#268BD2", "#D33682", "#859900", "#DC322F"},
		{"dracula", "#282A36", "#F8F8F2", "#B0B4C4", "#6272A4", "#44475A", "#8BE9FD", "#FF79C6", "#50FA7B", "#FF5555"},
		{"catppuccin", "#1E1E2E", "#CDD6F4", "#A6ADC8", "#585B70", "#313244", "#89B4FA", "#F38BA8", "#A6E3A1", "#F38BA8"},
		{"paper", "#FAFAFA", "#1F2328", "#57606A", "#C9D1D9", "#E7EEF6", "#245BB3", "#A6385C", "#2D6A46", "#A3281C"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			applyTheme(config.Preferences{Theme: tc.name, Accent: "blue"})
			if colorBackground != lipgloss.Color(tc.background) {
				t.Errorf("background = %v, want %s", colorBackground, tc.background)
			}
			if colorText != lipgloss.Color(tc.text) {
				t.Errorf("text = %v, want %s", colorText, tc.text)
			}
			if colorMuted != lipgloss.Color(tc.muted) {
				t.Errorf("muted = %v, want %s", colorMuted, tc.muted)
			}
			if colorFaint != lipgloss.Color(tc.faint) {
				t.Errorf("faint = %v, want %s", colorFaint, tc.faint)
			}
			if colorSelection != lipgloss.Color(tc.selection) {
				t.Errorf("selection = %v, want %s", colorSelection, tc.selection)
			}
			if colorAccent != lipgloss.Color(tc.blue) {
				t.Errorf("blue accent = %v, want %s", colorAccent, tc.blue)
			}
			if colorSuccess != lipgloss.Color(tc.success) {
				t.Errorf("success = %v, want %s", colorSuccess, tc.success)
			}
			if colorError != lipgloss.Color(tc.errColor) {
				t.Errorf("error = %v, want %s", colorError, tc.errColor)
			}
			if colorReadText != colorText || colorReadDim != colorMuted {
				t.Errorf("read colors = (%v, %v), want (%v, %v)", colorReadText, colorReadDim, colorText, colorMuted)
			}
			applyTheme(config.Preferences{Theme: tc.name, Accent: "rose"})
			if colorAccent != lipgloss.Color(tc.rose) {
				t.Errorf("rose accent = %v, want %s", colorAccent, tc.rose)
			}
		})
	}
}

func TestNamedThemesHaveUniqueBackgrounds(t *testing.T) {
	defer snapshotPalette()()
	seen := map[string]bool{}
	for _, name := range config.Themes {
		spec, ok := namedThemes[name]
		if !ok {
			continue
		}
		if seen[spec.background] {
			t.Errorf("theme %q reuses background %s", name, spec.background)
		}
		seen[spec.background] = true
		applyTheme(config.Preferences{Theme: name})
		if colorBackground == nil {
			t.Errorf("theme %q did not set a background", name)
		}
	}
}
