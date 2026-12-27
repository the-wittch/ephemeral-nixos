package main

import (
	"io"
	"os"
	"regexp"
	"strings"
)

// console is Linux's text console as a screen's output. There a bright colour is a normal one that's
// also bold: "not bold" darkens it again, and the next normal colour stays bright. Bubble Tea only
// sends what changed since the last piece of text, so it relies on the two being separate.
type console struct {
	*os.File
	colours consoleColours
}

// screenOutput is where the screens are drawn, or nil for the usual.
func screenOutput() io.Writer {
	if os.Getenv("TERM") != "linux" {
		return nil
	}
	return &console{File: os.Stdout}
}

// Write gets whole escape sequences: Bubble Tea writes a frame at a time.
func (c *console) Write(b []byte) (int, error) {
	if _, err := io.WriteString(c.File, c.colours.fix(string(b))); err != nil {
		return 0, err
	}
	return len(b), nil
}

// WriteString is Write: without it io.WriteString would use the file's own.
func (c *console) WriteString(s string) (int, error) { return c.Write([]byte(s)) }

// consoleColours is the text style the console was last given.
type consoleColours struct {
	bold, faint bool
	text        string
}

var sgr = regexp.MustCompile("\x1b\\[([0-9;]*)m")

func (c *consoleColours) fix(s string) string {
	return sgr.ReplaceAllStringFunc(s, func(seq string) string {
		return "\x1b[" + c.next(strings.Split(seq[2:len(seq)-1], ";")) + "m"
	})
}

// next gives the bold, the faint and the colour again whenever one of them changes, the colour last.
func (c *consoleColours) next(codes []string) string {
	start, changed, rest := "22", false, []string(nil)
	for i := 0; i < len(codes); i++ {
		code := codes[i]
		switch {
		case code == "" || code == "0":
			*c, start, changed, rest = consoleColours{}, "0", true, nil
		case code == "1":
			c.bold, changed = true, true
		case code == "2":
			c.faint, changed = true, true
		case code == "22":
			c.bold, c.faint, changed = false, false, true
		case code == "38" || code == "48":
			n := i + 1
			if n < len(codes) && codes[n] == "5" {
				n = i + 3
			} else if n < len(codes) && codes[n] == "2" {
				n = i + 5
			}
			long := strings.Join(codes[i:min(n, len(codes))], ";")
			if i = n - 1; code == "38" {
				c.text, changed = long, true
			} else {
				rest = append(rest, long)
			}
		case len(code) == 2 && (code[0] == '3' || code[0] == '9'):
			c.text, changed = code, true
		default:
			rest = append(rest, code)
		}
	}
	if !changed {
		return strings.Join(codes, ";")
	}
	out := []string{start}
	if c.bold {
		out = append(out, "1")
	}
	if c.faint {
		out = append(out, "2")
	}
	if c.text != "" {
		out = append(out, c.text)
	}
	return strings.Join(append(out, rest...), ";")
}
