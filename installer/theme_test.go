package main

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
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
	type colour struct{ Dark, Light, ANSI256, ANSI256Light string }
	var tokens struct {
		Terminal map[string]colour
		Surfaces map[string]colour
	}
	if err := json.Unmarshal(raw, &tokens); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]token{
		"muted": cSub, "faint": cDim, "brandPrimary": cAccent,
		"brandSecondary": cBlue, "success": cGreen, "warning": cYellow, "critical": cRed,
	} {
		want := tokens.Terminal[name]
		if want.Dark == "" {
			t.Errorf("%s: no such token in the config's file", name)
			continue
		}
		if name == "faint" && want.ANSI256 == "60" {
			want.ANSI256 = "244" // releases up to 7.3.3 have one that's hard to read
		}
		if got.dark.TrueColor != want.Dark || got.dark.ANSI256 != want.ANSI256 || got.light.TrueColor != want.Light ||
			// releases up to 7.3.3 have no slot for a light background
			(want.ANSI256Light != "" && got.light.ANSI256 != want.ANSI256Light) {
			t.Errorf("%s: theme.go has %+v, the token is %+v", name, got, want)
		}
	}
	if want := tokens.Surfaces["background"].Dark; cBase.dark.TrueColor != want {
		t.Errorf("background: theme.go has %s, the token is %s", cBase.dark.TrueColor, want)
	}
}

func TestTheTerminalsAnswerPicksTheShades(t *testing.T) {
	defer setColours(false)
	m := newTestModel(t)
	m = update(t, m, tea.BackgroundColorMsg{Color: color.White})
	if !lightBackground {
		t.Error("a white background should get the light shades")
	}
	for i, in := range m.inputs() {
		if in.Styles().Cursor.Color != cAccent.light.pick() {
			t.Errorf("field %d still has the dark background's cursor", i)
		}
	}
	update(t, m, tea.BackgroundColorMsg{Color: color.Black})
	if lightBackground {
		t.Error("a black background should get the dark shades")
	}
	for _, term := range []string{"linux", "vt220"} {
		t.Setenv("TERM", term)
		if askBackground() != nil {
			t.Errorf("%s doesn't answer, so it shouldn't be asked", term)
		}
	}
}
