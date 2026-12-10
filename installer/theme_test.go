package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// The colours are the config's design tokens, as the ephemeral command's are, so the installer
// and the installed system look the same. The build passes the pinned release's token file.
func TestTheColoursAreTheConfigsTokens(t *testing.T) {
	path := os.Getenv("EPHEMERAL_TOKENS")
	if path == "" {
		t.Skip("EPHEMERAL_TOKENS isn't set; the package build sets it")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	type colour struct{ Dark, ANSI256 string }
	var tokens struct {
		Terminal map[string]colour
		Surfaces map[string]colour
	}
	if err := json.Unmarshal(raw, &tokens); err != nil {
		t.Fatal(err)
	}
	check := func(name string, got lipgloss.CompleteColor, want colour, slot bool) {
		t.Helper()
		if want.Dark == "" {
			t.Errorf("%s: no such token in the config's file", name)
			return
		}
		if got.TrueColor != want.Dark || (slot && got.ANSI256 != want.ANSI256) {
			t.Errorf("%s: theme.go has %s/%s, the token is %s/%s", name, got.TrueColor, got.ANSI256, want.Dark, want.ANSI256)
		}
	}
	for name, c := range map[string]lipgloss.CompleteColor{
		"muted": cSub, "faint": cDim, "surfaceSelected": cSurface, "brandPrimary": cAccent,
		"brandSecondary": cBlue, "success": cGreen, "warning": cYellow, "critical": cRed,
	} {
		check(name, c, tokens.Terminal[name], true)
	}
	// these two are the page's own, which the ephemeral command leaves to the terminal, so the
	// token file has no 256-colour slot for them
	check("background", cBase, tokens.Surfaces["background"], false)
	check("text", cText, tokens.Surfaces["text"], false)
}
