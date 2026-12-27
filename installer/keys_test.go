package main

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/muesli/termenv"
)

func TestKeysAreTheOnesTheyAlwaysWere(t *testing.T) {
	for want, keys := range map[string][]tea.KeyPressMsg{
		"enter": {
			{Code: tea.KeyEnter}, {Code: tea.KeyEnter, Mod: tea.ModShift}, {Code: tea.KeyEnter, Mod: tea.ModCtrl},
			{Code: tea.KeyKpEnter}, {Code: 'm', Mod: tea.ModCtrl}, {Code: tea.KeyEnter, Mod: tea.ModCapsLock},
		},
		"tab":       {{Code: tea.KeyTab}, {Code: 'i', Mod: tea.ModCtrl}, {Code: tea.KeyTab, Mod: tea.ModNumLock}},
		"shift+tab": {{Code: tea.KeyTab, Mod: tea.ModShift}},
		"esc":       {{Code: tea.KeyEscape}, {Code: '[', Mod: tea.ModCtrl}},
		"backspace": {{Code: tea.KeyBackspace}, {Code: tea.KeyBackspace, Mod: tea.ModShift}},
		"space":     {{Code: tea.KeySpace, Text: " "}, {Code: tea.KeySpace, Mod: tea.ModShift, Text: " "}},
		"ctrl+c":    {{Code: 'c', Mod: tea.ModCtrl}, {Code: 'c', Mod: tea.ModCtrl | tea.ModShift}, {Code: 'c', Mod: tea.ModCtrl | tea.ModCapsLock}},
		"alt+enter": {{Code: tea.KeyEnter, Mod: tea.ModAlt}},
		"Q":         {{Code: 'q', ShiftedCode: 'Q', Mod: tea.ModShift, Text: "Q"}},
	} {
		for _, k := range keys {
			if got := plainKey(k).String(); got != want {
				t.Errorf("%#v is %q, want %q", k, got, want)
			}
		}
	}
}

func TestPasteGoesInTheField(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	// no field here, so nothing happens, also not what the characters do as keys
	m = update(t, m, tea.PasteMsg{Content: "q\n"})
	wantStep(t, m, stType)
	m = press(t, m, enter, enter)
	wantStep(t, m, stApps)
	m = press(t, m, typed("/"))
	m = update(t, m, tea.PasteMsg{Content: "dock"})
	if m.appQuery.Value() != "dock" {
		t.Errorf("searching for %q", m.appQuery.Value())
	}
	m = press(t, m, enter, enter)
	wantStep(t, m, stMachine)
	m = press(t, m, enter, enter, enter, enter)
	wantStep(t, m, stSecrets)
	m = update(t, m, tea.PasteMsg{Content: "correct horse"})
	if m.secretIn[0].Value() != "correct horse" {
		t.Error("the passphrase wasn't pasted")
	}
	if s := m.View().Content; strings.Contains(s, "correct") || strings.Contains(s, "horse") {
		t.Error("the screen shows the passphrase")
	}
}

func TestAPasteLosesItsLineEnd(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter, enter, enter, enter, enter, enter)
	wantStep(t, m, stSecrets)
	for i, end := range []string{"\n", "\r\n", "\r", ""} {
		text := "correct horse battery"
		if i > 1 {
			text = "hunter2 staple"
		}
		m = update(t, m, tea.PasteMsg{Content: text + end})
		if got := m.secretIn[i].Value(); got != text {
			t.Errorf("%s: pasting %q gives %q", secretLabels[i], text+end, got)
		}
		m = press(t, m, enter)
	}
	if m.step == stSecrets {
		t.Fatalf("the pasted ones aren't taken: %s", m.note)
	}
	if m.a.Passphrase != "correct horse battery" || m.a.Password != "hunter2 staple" {
		t.Errorf("it goes on with %q and %q", m.a.Passphrase, m.a.Password)
	}
}

func TestColoursFollowTheTerminal(t *testing.T) {
	// the tests' own output isn't a terminal
	was := termenv.DefaultOutput()
	termenv.SetDefaultOutput(termenv.NewOutput(os.Stdout, termenv.WithTTY(true)))
	defer termenv.SetDefaultOutput(was)
	for _, c := range []struct {
		term, colorterm, noColor string
		want                     colorprofile.Profile
	}{
		{"linux", "", "", colorprofile.ANSI},
		{"xterm-256color", "", "", colorprofile.ANSI256},
		{"xterm-256color", "truecolor", "", colorprofile.TrueColor},
		{"vt220", "", "", colorprofile.NoTTY},
		{"linux", "", "1", colorprofile.NoTTY},
		{"xterm-256color", "truecolor", "yes", colorprofile.NoTTY},
	} {
		t.Setenv("TERM", c.term)
		t.Setenv("COLORTERM", c.colorterm)
		t.Setenv("NO_COLOR", c.noColor)
		if got := terminalProfile(); got != c.want {
			t.Errorf("TERM=%s COLORTERM=%s NO_COLOR=%s: %v, want %v", c.term, c.colorterm, c.noColor, got, c.want)
		}
	}
}
