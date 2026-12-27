package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsoleColours(t *testing.T) {
	for name, c := range map[string]struct{ in, want string }{
		"bright after bold":           {"\x1b[1;95mTitle\x1b[90;22m label", "\x1b[22;1;95mTitle\x1b[22;90m label"},
		"no longer bold, same colour": {"\x1b[1;90ma\x1b[22mb", "\x1b[22;1;90ma\x1b[22;90mb"},
		"dark text after bright":      {"\x1b[90ma\x1b[30;45mb", "\x1b[22;90ma\x1b[22;30;45mb"},
		"default after bright":        {"\x1b[97ma\x1b[39mb", "\x1b[22;97ma\x1b[22;39mb"},
		"stays bold":                  {"\x1b[1;37ma\x1b[34mb", "\x1b[22;1;37ma\x1b[22;1;34mb"},
		"faint":                       {"\x1b[2;37ma\x1b[90mb", "\x1b[22;2;37ma\x1b[22;2;90mb"},
		"reset":                       {"\x1b[1;95ma\x1b[mb\x1b[4mc\x1b[0;31md", "\x1b[22;1;95ma\x1b[0mb\x1b[4mc\x1b[0;31md"},
		"background only":             {"\x1b[90ma\x1b[45mb\x1b[49mc", "\x1b[22;90ma\x1b[45mb\x1b[49mc"},
		"256 colours":                 {"\x1b[38;5;1;48;5;22mb\x1b[22mc", "\x1b[22;38;5;1;48;5;22mb\x1b[22;38;5;1mc"},
		"cut short":                   {"\x1b[38;5mb\x1b[38mc", "\x1b[22;38;5mb\x1b[22;38mc"},
		"not a colour":                {"\x1b[2;89H\x1b[?25l\x1b[>4;1m1 of 10", "\x1b[2;89H\x1b[?25l\x1b[>4;1m1 of 10"},
	} {
		if got := new(consoleColours).fix(c.in); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestConsoleChangesAllThatIsWritten(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c := &console{File: f}
	const in, want = "\x1b[1;90ma\x1b[22mb\x1b[m", "\x1b[22;1;90ma\x1b[22;90mb\x1b[0m"
	if n, err := c.Write([]byte(in)); n != len(in) || err != nil {
		t.Fatal(n, err)
	}
	if n, err := io.WriteString(c, in); n != len(in) || err != nil {
		t.Fatal(n, err)
	}
	if n, err := io.Copy(c, strings.NewReader(in)); n != int64(len(in)) || err != nil {
		t.Fatal(n, err)
	}
	if got, _ := os.ReadFile(f.Name()); string(got) != want+want+want {
		t.Errorf("%q", got)
	}
}
