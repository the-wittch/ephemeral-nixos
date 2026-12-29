package main

import (
	"image/color"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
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

// a colour on a dark background and on a light one
type token struct{ dark, light completeColor }

// The site's colours, from the config's modules/branding/tokens.json, which theme_test.go checks
// these against; the 256-colour slots are the ones the ephemeral command uses. The 16-colour
// numbers are slots of the ISO's console palette (modules/iso.nix), built from the same file, so
// the plain console shows the same colours, just fewer of them. Ordinary text has none: it's the
// terminal's own, which reads on any background.
var (
	cSub    = token{completeColor{"#9a97b3", "103", mutedSlot()}, completeColor{"#625e7a", "60", mutedSlot()}}
	cDim    = token{completeColor{"#817e9e", "244", "8"}, completeColor{"#76738c", "243", "8"}}
	cAccent = token{completeColor{"#c4a0fb", "183", "5"}, completeColor{"#6f4bc0", "61", "5"}}
	cBlue   = token{completeColor{"#8cc8f2", "117", "4"}, completeColor{"#2f6f9e", "25", "4"}}
	cGreen  = token{completeColor{"#a6e3a1", "151", "2"}, completeColor{"#2e7d32", "28", "2"}}
	cYellow = token{completeColor{"#f0c27a", "222", "3"}, completeColor{"#8a5d0f", "94", "3"}}
	cRed    = token{completeColor{"#f0919b", "210", "1"}, completeColor{"#b4323f", "131", "1"}}
	// text on the accent
	cBase = token{completeColor{"#0e0d16", "233", "0"}, completeColor{"#ffffff", "231", "15"}}
)

// the ISO's palette has the muted colour in 15, which is bright white anywhere else
func mutedSlot() string {
	if os.Getenv("TERM") == "linux" {
		return "15"
	}
	return "8"
}

// set by the terminal's answer, if it gives one
var lightBackground bool

func (t token) pick() color.Color {
	if lightBackground {
		return t.light.pick()
	}
	return t.dark.pick()
}

var (
	sText = lipgloss.NewStyle()
	sBold = lipgloss.NewStyle().Bold(true)

	sSub, sDim, sAccent, sTitle, sBlue, sGreen, sYellow, sRed, sCursor, sTag lipgloss.Style
)

func init() { setColours(false) }

func setColours(light bool) {
	lightBackground = light
	in := func(t token) lipgloss.Style { return lipgloss.NewStyle().Foreground(t.pick()) }
	sSub, sDim, sAccent = in(cSub), in(cDim), in(cAccent)
	sTitle = in(cAccent).Bold(true)
	sBlue, sGreen, sYellow, sRed = in(cBlue), in(cGreen), in(cYellow), in(cRed)
	sCursor = in(cBase).Background(cAccent.pick())
	sTag = in(cYellow)
}

// Asks for the background, without waiting: it stays dark, as the site is, until an answer comes.
// The Linux console and a serial line don't give one.
func askBackground() tea.Msg {
	switch term := os.Getenv("TERM"); {
	case term == "linux", term == "dumb", strings.HasPrefix(term, "vt"):
		return nil
	}
	return tea.RequestBackgroundColor()
}

// The Linux console's 512-glyph fonts lack ✓, ▸, ○, braille and half blocks, so it gets a set
// made of what Lat2-Terminus16 and ter-v24n both have. ter-v24n draws an arrow for ▲.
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
	cursor: "▶", done: "■", failed: "x", pending: "·", dot: "•", warn: "!",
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
