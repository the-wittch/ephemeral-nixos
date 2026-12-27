package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// The program itself, without a terminal. Bubble Tea opens TEA_TRACE's file before it looks for
// one, so this also shows that no key press would be written there.
func TestWithoutATerminalItFails(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	trace := filepath.Join(dir, "trace")
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), "RUN_MAIN=1", "TMPDIR="+dir, "TEA_TRACE="+trace)
	// a session of its own, so it can't find the terminal the tests may run in
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), "error:") {
		t.Errorf("it ended with %v, saying %q", err, out)
	}
	if _, err := os.Stat(trace); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("it opened TEA_TRACE's file (%v)", err)
	}
}
