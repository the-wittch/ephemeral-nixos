package main

import (
	"image/color"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/muesli/termenv"
)

// The colours the terminal gets, by termenv's rules. Bubble Tea has its own, but they also colour
// a serial console (vt220), start tmux info, and take only some values of NO_COLOR.
var profile = terminalProfile()

func terminalProfile() colorprofile.Profile {
	switch termenv.EnvColorProfile() {
	case termenv.TrueColor:
		return colorprofile.TrueColor
	case termenv.ANSI256:
		return colorprofile.ANSI256
	case termenv.ANSI:
		return colorprofile.ANSI
	}
	return colorprofile.NoTTY
}

// Lip Gloss has a type like this in its compat package, which asks the terminal for its background
// when it's imported, and waits for an answer the Linux console doesn't give.
type completeColor struct{ TrueColor, ANSI256, ANSI string }

func (c completeColor) pick() color.Color {
	return lipgloss.Complete(profile)(lipgloss.Color(c.ANSI), lipgloss.Color(c.ANSI256), lipgloss.Color(c.TrueColor))
}

// The site's colours, from the config's modules/branding/tokens.json, which theme_test.go checks
// these against; the 256-colour slots are the ones the ephemeral command uses. The 16-colour
// numbers are slots of the ISO's console palette (modules/iso.nix), built from the same file, so
// the plain console shows the same colours, just fewer of them.
var (
	cText    = completeColor{TrueColor: "#d9d8ea", ANSI256: "189", ANSI: "7"}
	cSub     = completeColor{TrueColor: "#9a97b3", ANSI256: "103", ANSI: "15"}
	cDim     = completeColor{TrueColor: "#817e9e", ANSI256: "60", ANSI: "8"}
	cSurface = completeColor{TrueColor: "#24213a", ANSI256: "236", ANSI: "8"}
	cBase    = completeColor{TrueColor: "#0e0d16", ANSI256: "233", ANSI: "0"}
	cAccent  = completeColor{TrueColor: "#c4a0fb", ANSI256: "183", ANSI: "5"}
	cBlue    = completeColor{TrueColor: "#8cc8f2", ANSI256: "117", ANSI: "4"}
	cGreen   = completeColor{TrueColor: "#a6e3a1", ANSI256: "151", ANSI: "2"}
	cYellow  = completeColor{TrueColor: "#f0c27a", ANSI256: "222", ANSI: "3"}
	cRed     = completeColor{TrueColor: "#f0919b", ANSI256: "210", ANSI: "1"}
)

var (
	sText   = lipgloss.NewStyle().Foreground(cText.pick())
	sBold   = lipgloss.NewStyle().Foreground(cText.pick()).Bold(true)
	sSub    = lipgloss.NewStyle().Foreground(cSub.pick())
	sDim    = lipgloss.NewStyle().Foreground(cDim.pick())
	sAccent = lipgloss.NewStyle().Foreground(cAccent.pick())
	sTitle  = lipgloss.NewStyle().Foreground(cAccent.pick()).Bold(true)
	sBlue   = lipgloss.NewStyle().Foreground(cBlue.pick())
	sGreen  = lipgloss.NewStyle().Foreground(cGreen.pick())
	sYellow = lipgloss.NewStyle().Foreground(cYellow.pick())
	sRed    = lipgloss.NewStyle().Foreground(cRed.pick())
	sCursor = lipgloss.NewStyle().Foreground(cBase.pick()).Background(cAccent.pick())
	sSel    = lipgloss.NewStyle().Background(cSurface.pick())
	sTag    = lipgloss.NewStyle().Foreground(cText.pick()).Background(cSurface.pick())
)

// The Linux console's 512-glyph fonts lack ✓, ▸, ○, braille and half blocks, so it gets a set
// made of what Lat2-Terminus16 and ter-v24n both have.
type glyphSet struct {
	cursor, done, failed, pending, dot, warn, barOn, barOff, rule, checked, unchecked string
	secret                                                                            rune // shown for each typed character of a passphrase
	spinner                                                                           []string
	blockWord                                                                         bool
}

var richGlyphs = glyphSet{
	cursor: "▸", done: "✓", failed: "✗", pending: "○", dot: "●", warn: "▲",
	barOn: "━", barOff: "━", rule: "━", checked: "[x]", unchecked: "[ ]",
	secret:    '❄',
	spinner:   []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	blockWord: true,
}

var consoleGlyphs = glyphSet{
	cursor: "▶", done: "■", failed: "x", pending: "·", dot: "•", warn: "▲",
	barOn: "█", barOff: "░", rule: "─", checked: "[x]", unchecked: "[ ]",
	secret:  '•',
	spinner: []string{"|", "/", "-", "\\"},
}

func pickGlyphs() glyphSet {
	if os.Getenv("TERM") == "linux" || os.Getenv("EPHEMERAL_CONSOLE_GLYPHS") == "1" {
		return consoleGlyphs
	}
	return richGlyphs
}

var g = pickGlyphs()
