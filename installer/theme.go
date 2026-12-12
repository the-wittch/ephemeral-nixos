package main

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// The site's colours, from the config's modules/branding/tokens.json, which theme_test.go checks
// these against; the 256-colour slots are the ones the ephemeral command uses. The 16-colour
// numbers are slots of the ISO's console palette (modules/iso.nix), built from the same file, so
// the plain console shows the same colours, just fewer of them.
var (
	cText    = lipgloss.CompleteColor{TrueColor: "#d9d8ea", ANSI256: "189", ANSI: "7"}
	cSub     = lipgloss.CompleteColor{TrueColor: "#9a97b3", ANSI256: "103", ANSI: "15"}
	cDim     = lipgloss.CompleteColor{TrueColor: "#817e9e", ANSI256: "60", ANSI: "8"}
	cSurface = lipgloss.CompleteColor{TrueColor: "#24213a", ANSI256: "236", ANSI: "8"}
	cBase    = lipgloss.CompleteColor{TrueColor: "#0e0d16", ANSI256: "233", ANSI: "0"}
	cAccent  = lipgloss.CompleteColor{TrueColor: "#c4a0fb", ANSI256: "183", ANSI: "5"}
	cBlue    = lipgloss.CompleteColor{TrueColor: "#8cc8f2", ANSI256: "117", ANSI: "4"}
	cGreen   = lipgloss.CompleteColor{TrueColor: "#a6e3a1", ANSI256: "151", ANSI: "2"}
	cYellow  = lipgloss.CompleteColor{TrueColor: "#f0c27a", ANSI256: "222", ANSI: "3"}
	cRed     = lipgloss.CompleteColor{TrueColor: "#f0919b", ANSI256: "210", ANSI: "1"}
)

var (
	sText   = lipgloss.NewStyle().Foreground(cText)
	sBold   = lipgloss.NewStyle().Foreground(cText).Bold(true)
	sSub    = lipgloss.NewStyle().Foreground(cSub)
	sDim    = lipgloss.NewStyle().Foreground(cDim)
	sAccent = lipgloss.NewStyle().Foreground(cAccent)
	sTitle  = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	sBlue   = lipgloss.NewStyle().Foreground(cBlue)
	sGreen  = lipgloss.NewStyle().Foreground(cGreen)
	sYellow = lipgloss.NewStyle().Foreground(cYellow)
	sRed    = lipgloss.NewStyle().Foreground(cRed)
	sCursor = lipgloss.NewStyle().Foreground(cBase).Background(cAccent)
	sSel    = lipgloss.NewStyle().Background(cSurface)
	sTag    = lipgloss.NewStyle().Foreground(cText).Background(cSurface)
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
