package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var installSteps = []string{
	"Get ready",
	"Partition and encrypt the disk",
	"Detect the hardware",
	"Build and install the system",
	"Install the boot loader",
}

// which step a line of install.sh output starts, or -1
func stepOf(line string) int {
	switch line {
	case "::stage partition":
		return 1
	case "::stage hardware":
		return 2
	case "::stage install":
		return 3
	}
	// nixos-install's own output, so the one step install.sh can't mark itself
	if strings.HasPrefix(line, "installing the boot loader") {
		return 4
	}
	return -1
}

// the ::stage lines are for stepOf, not for reading
func isMarker(line string) bool { return strings.HasPrefix(line, "::stage ") }

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\r`)

func cleanLine(s string) string { return printable(ansiRe.ReplaceAllString(s, "")) }

// The settings.json the install starts with, under the config's names and in the order they're
// written. install.sh takes the file as it is, so a new setting is a field here and its question.
type settings struct {
	Hostname    string   `json:"hostname"`
	Username    string   `json:"username"`
	Disk        string   `json:"diskDevice"`
	Swap        string   `json:"swapSize"`
	Timezone    string   `json:"timeZone"`
	Desktop     string   `json:"desktop"`
	Profile     string   `json:"profile"`
	Nvidia      string   `json:"nvidia"`
	Layout      string   `json:"keyboardLayout"`
	Variant     string   `json:"keyboardVariant"`
	Locale      string   `json:"locale"`
	Extras      bool     `json:"extras"`
	Laptop      bool     `json:"laptop"`
	Fingerprint bool     `json:"fingerprint"`
	OpenSnitch  bool     `json:"useOpenSnitch"`
	SSHAgent    string   `json:"sshAgent,omitempty"`
	AgentSocket string   `json:"sshAgentSocket,omitempty"`
	Vault       string   `json:"passSshVault,omitempty"`
	DNS         string   `json:"encryptedDns,omitempty"`
	CustomDNS   []string `json:"customDns,omitempty"`
	SecureBoot  bool     `json:"secureBoot,omitempty"`
	Server      bool     `json:"server,omitempty"`
	SSHKeys     []string `json:"sshKeys,omitempty"`
}

// The settings, and what install.sh takes besides them. --answers reads them from a file; the
// screens fill them in.
type answers struct {
	settings
	// goes in a file of its own, not in settings.json
	ControlDID string   `json:"controldResolver"`
	Apps       []string `json:"apps"`
	Passphrase string   `json:"passphrase"`
	Password   string   `json:"password"`
	Hardware   string   `json:"hardwareConfig"`
	// --answers has to name the disk again, as the screens make you type it
	ConfirmDisk string `json:"confirmDisk"`
	// what the disk was when it was picked, so install.sh can tell if it's changed since
	DiskID string `json:"-"`
}

func defaultAnswers() answers {
	return answers{settings: settings{
		Desktop: "umbriel", Nvidia: "none", Layout: "us", Locale: "en_US.UTF-8", Timezone: "UTC",
		Profile: "full", OpenSnitch: true, SSHAgent: "desktop", Vault: "Personal", DNS: "none",
		Hostname: "nixos", Username: "nixuser", Swap: "4G",
	}}
}

func readAnswers(path string) (answers, error) {
	a := defaultAnswers()
	b, err := os.ReadFile(path)
	if err != nil {
		return a, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return a, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkAnswerKeys(fields); err != nil {
		return a, fmt.Errorf("%s: %w", path, err)
	}
	if err := json.Unmarshal(b, &a); err != nil {
		return a, fmt.Errorf("%s: %w", path, err)
	}
	// from before config 7.2.0; an sshAgent next to it is newer
	if old, ok := fields["usePassSshAgent"]; ok {
		var on bool
		if err := json.Unmarshal(old, &on); err != nil {
			return a, fmt.Errorf("%s: usePassSshAgent: true or false", path)
		}
		if _, ok := fields["sshAgent"]; on && !ok {
			a.SSHAgent = "proton-pass"
		}
	}
	// the id alone is enough to pick Control D
	if a.ControlDID != "" && a.DNS == "none" {
		a.DNS = "controld"
	}
	return a, a.check()
}

// A language or time zone that looks right but doesn't exist passes the config's rules. The
// language would stop the install after the disk is erased, and the clock would run on UTC.
func (a answers) checkRegion(lists, zoneinfo string) error {
	var errs []error
	known := locales(lists)
	if strings.HasSuffix(a.Locale, ".UTF-8") && len(known) > 0 &&
		!slices.ContainsFunc(known, func(i item) bool { return i.Code == a.Locale }) {
		errs = append(errs, fmt.Errorf("locale: there's no %s", a.Locale))
	}
	if _, err := os.Stat(zoneinfo); err == nil {
		if _, err := os.Stat(filepath.Join(zoneinfo, a.Timezone)); err != nil {
			errs = append(errs, fmt.Errorf("timeZone: there's no %s", a.Timezone))
		}
	}
	return errors.Join(errs...)
}

// A misspelled key, such as useOpenSnitch or secureBoot, would otherwise leave its setting at
// the default without a word.
func checkAnswerKeys(fields map[string]json.RawMessage) error {
	taken := map[string]bool{}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[answers]()) {
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
			taken[name] = true
		}
	}
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		switch {
		case taken[key]:
		// from before config 7.0.0; controldResolver has always been what turned Control D on
		case key == "useControlD":
		// from before config 7.2.0; readAnswers takes it for sshAgent
		case key == "usePassSshAgent":
		case rules.settings[key]:
			errs = append(errs, fmt.Errorf("%s isn't set by the installer; put it in settings.json after the install", key))
		default:
			errs = append(errs, fmt.Errorf("%s isn't a key the installer knows; check its spelling", key))
		}
	}
	return errors.Join(errs...)
}

// the file holds the passphrase and the password in plain text
func answersFileWarning(path string) string {
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm()&0o077 == 0 {
		return ""
	}
	return fmt.Sprintf("%s holds the passphrase and password, and other users can read it; chmod 600 it, and delete it once the install is done", path)
}

func (a answers) check() error {
	var errs []error
	add := func(field string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", field, err))
		}
	}
	if a.Disk == "" {
		add("diskDevice", errors.New("missing"))
	}
	add("desktop", checkDesktop(a.Desktop))
	add("nvidia", checkNvidia(a.Nvidia))
	add("profile", checkProfile(a.Profile))
	add("hostname", checkHostname(a.Hostname))
	add("username", checkUsername(a.Username))
	add("swapSize", checkSwap(a.Swap))
	add("timeZone", checkTimezone(a.Timezone))
	add("keyboardLayout", checkLayout(a.Layout))
	add("keyboardVariant", checkVariant(a.Variant))
	add("locale", checkLocale(a.Locale))
	add("passphrase", checkPassphrase(a.Passphrase, ""))
	add("password", checkPassword(a.Password, ""))
	add("sshAgent", checkSSHAgent(a.SSHAgent))
	switch a.SSHAgent {
	case "proton-pass":
		add("passSshVault", checkVault(a.Vault))
	case "custom":
		if a.AgentSocket == "" {
			add("sshAgentSocket", errors.New(`missing, with "sshAgent": "custom"`))
		}
		add("sshAgentSocket", checkSocket(a.AgentSocket))
	}
	add("encryptedDns", checkDNS(a.DNS))
	if a.DNS == "controld" {
		add("controldResolver", checkControlD(a.ControlDID))
	} else if a.ControlDID != "" {
		add("encryptedDns", errors.New("can't be on together with Control D"))
	}
	if a.DNS == "custom" {
		add("customDns", checkCustomDNS(strings.Join(a.CustomDNS, " ")))
	}
	if a.Desktop == "none" && !a.Server {
		add("server", errors.New(`has to be true with "desktop": "none", since SSH is the only way in`))
	}
	if a.Server && len(a.SSHKeys) == 0 {
		add("sshKeys", errors.New("a server needs at least one, or nobody can log in"))
	}
	for _, k := range a.SSHKeys {
		add("sshKeys", checkSSHKey(k))
	}
	return errors.Join(errs...)
}

// install.sh honours these from its environment; the screens and --answers never show them, so
// they don't pass them on from the environment the installer was started in
var overrides = []string{"FORCE_DISK", "ALLOW_DISK_IN_USE", "ALLOW_INSTALLER_IMAGE", "ALLOW_STORAGE_MEMBER", "HARDWARE_CONFIG", "DISK_ID", "PASSPHRASE_FD", "PASSWORD_HASH", "PASSWORD_HASH_FD"}

func inheritedEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(overrides, key) {
			out = append(out, kv)
		}
	}
	return out
}

// The answers as the review shows them: for the small install it leaves out the options, so what
// was ticked under Full before going back isn't sent either.
func (a answers) reviewed() answers {
	if a.Profile == "minimal" {
		a.SecureBoot, a.Fingerprint = false, false
		a.DNS, a.CustomDNS = "none", nil
	}
	if a.Desktop == "none" {
		a.SSHAgent = "desktop"
	}
	return a
}

// The answers without what the rest of them rules out, and with what the machine decides.
func (a answers) settled() answers {
	full := a.Profile == "full"
	a.Laptop = hasBattery()
	a.Extras = a.Extras && full
	// Bitwarden and 1Password are apps on the desktop
	if !full || a.Desktop == "none" && (a.SSHAgent == "bitwarden" || a.SSHAgent == "1password") {
		a.SSHAgent = "desktop"
	}
	if !full {
		a.Apps = nil
		if a.DNS == "controld" {
			a.DNS = "none"
		}
	}
	if a.SSHAgent != "proton-pass" {
		a.Vault = ""
	}
	if a.SSHAgent != "custom" {
		a.AgentSocket = ""
	}
	if a.SSHAgent == "desktop" {
		a.SSHAgent = ""
	}
	if a.DNS != "controld" {
		a.ControlDID = ""
	}
	if a.DNS != "custom" {
		a.CustomDNS = nil
	}
	if a.DNS == "none" {
		a.DNS = ""
	}
	if !a.Server {
		a.SSHKeys = nil
	}
	return a
}

// settings.json, one setting on a line
func (s settings) json() ([]byte, error) {
	var lines []string
	v := reflect.ValueOf(s)
	for i := range v.NumField() {
		name, opt, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		if opt == "omitempty" && v.Field(i).IsZero() {
			continue
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		// a key's comment can have <alice@laptop> in it
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v.Field(i).Interface()); err != nil {
			return nil, err
		}
		lines = append(lines, fmt.Sprintf("  %q: %s", name, strings.TrimSpace(b.String())))
	}
	return []byte("{\n" + strings.Join(lines, ",\n") + "\n}\n"), nil
}

// what install.sh takes besides the settings, for answers that are settled
func (a answers) env(settingsFile string) []string {
	env := append(inheritedEnv(),
		"SETTINGS_FILE="+settingsFile,
		"CONFIRM=YES",
		"CONTROLD_RESOLVER="+a.ControlDID,
		"APPS="+strings.Join(a.Apps, " "),
		"FLAKE_ATTR=nixos",
	)
	if a.Hardware != "" {
		env = append(env, "HARDWARE_CONFIG="+a.Hardware)
	}
	if a.DiskID != "" {
		env = append(env, "DISK_ID="+a.DiskID)
	}
	return env
}

func hashPassword(pw string) (string, error) {
	cmd := exec.Command("mkpasswd", "-m", "yescrypt", "--stdin")
	cmd.Stdin = strings.NewReader(pw)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("mkpasswd: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Where a running install keeps its output and, once it ends, its exit status. install.sh runs
// in a session of its own writing there, so the screens can quit, crash or reattach without
// taking the install down with them.
type runDir struct{ dir, out, status, pid string }

func newRunDir(dryRun bool) runDir {
	dir := "/run/ephemeral-install"
	if dryRun {
		dir = filepath.Join(os.TempDir(), "ephemeral-install-dry-run")
	}
	return runDir{dir, filepath.Join(dir, "output"), filepath.Join(dir, "status"), filepath.Join(dir, "pid")}
}

// The wrapper started a session of its own, so its group is it and everything it started: an
// install whose wrapper was killed is still going.
func (r runDir) alive() bool {
	pid, err := strconv.Atoi(readTrim(r.pid))
	if err != nil || pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil || syscall.Kill(-pid, 0) == nil
}

func (r runDir) running() bool {
	_, done := r.finished()
	return !done && r.alive()
}

// started, gone, and never wrote its status: killed, or out of memory or space
func (r runDir) died() bool {
	if readTrim(r.pid) == "" || r.alive() {
		return false
	}
	// after alive, since the status is the last thing it writes
	_, done := r.finished()
	return !done
}

var errDied = errors.New("install.sh stopped without saying how it went; it was killed, or ran out of memory or space")

func (r runDir) finished() (code int, done bool) {
	s := readTrim(r.status)
	if s == "" {
		return 0, false
	}
	code, err := strconv.Atoi(s)
	if err != nil {
		return 1, true
	}
	return code, true
}

// Starts install.sh. The passphrase goes on file descriptor 3 and the login password's hash on
// 4, each through a pipe filled and closed before the start: never in the environment or on a
// command line. install.sh reads both at once and closes them, and its standard input is empty,
// so nothing it runs can read them, and a question it asks by mistake ends the install instead of
// taking the passphrase as the answer.
func launch(cfg config, r runDir, a answers) error {
	// another copy of the screens may have started one since this one opened
	if r.running() {
		return errors.New("an install is already running; start ephemeral-install without --answers to see it")
	}
	if err := os.RemoveAll(r.dir); err != nil {
		return err
	}
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(r.out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()

	script := filepath.Join(cfg.scriptsDir, "install.sh")
	hash := "dry-run"
	if cfg.dryRun {
		script = filepath.Join(r.dir, "pretend-install.sh")
		if err := os.WriteFile(script, []byte(pretendInstall), 0o700); err != nil {
			return err
		}
	} else if hash, err = hashPassword(a.Password); err != nil {
		return err
	}
	passphrase, err := filledPipe(a.Passphrase)
	if err != nil {
		return err
	}
	defer passphrase.Close()
	hashed, err := filledPipe(hash)
	if err != nil {
		return err
	}
	defer hashed.Close()

	cmd := exec.Command("sh", "-c", `"$0"; echo "$?" > "$1"`, script, r.status)
	cmd.Dir = "/"
	a = a.settled()
	settingsFile := filepath.Join(r.dir, "settings.json")
	b, err := a.settings.json()
	if err != nil {
		return err
	}
	if err := os.WriteFile(settingsFile, b, 0o600); err != nil {
		return err
	}
	cmd.Env = a.env(settingsFile)
	if cfg.dryRun {
		cmd.Env = append(cmd.Env, fmt.Sprintf("DRY_RUN_PAUSE=%.3f", dryRunPause.Seconds()))
	}
	cmd.Env = append(cmd.Env, "PASSPHRASE_FD=3", "PASSWORD_HASH_FD=4")
	cmd.ExtraFiles = []*os.File{passphrase, hashed}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := os.WriteFile(r.pid, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// reads the output as it grows, a whole line at a time
type follower struct {
	path    string
	off     int64
	partial []byte
}

func (f *follower) next() []string {
	file, err := os.Open(f.path)
	if err != nil {
		return nil
	}
	defer file.Close()
	if _, err := file.Seek(f.off, io.SeekStart); err != nil {
		return nil
	}
	b, _ := io.ReadAll(file)
	f.off += int64(len(b))
	b = append(f.partial, b...)
	i := bytes.LastIndexByte(b, '\n')
	if i < 0 {
		f.partial = b
		return nil
	}
	f.partial = append([]byte(nil), b[i+1:]...)
	var lines []string
	for _, l := range strings.Split(string(b[:i]), "\n") {
		lines = append(lines, cleanLine(l))
	}
	return lines
}

func headlessReady(a answers) error {
	if a.ConfirmDisk != filepath.Base(a.Disk) {
		return fmt.Errorf("the answers erase %s, so they need \"confirmDisk\": %q", a.Disk, filepath.Base(a.Disk))
	}
	return nil
}

// --answers: no screens, the output on stdout, install.sh's exit status as ours
func runHeadless(cfg config, a answers) int {
	r := newRunDir(cfg.dryRun)
	if err := headlessReady(a); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if err := launch(cfg, r, a); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	f := follower{path: r.out}
	for {
		for _, l := range f.next() {
			fmt.Println(l)
		}
		if code, done := r.finished(); done {
			for _, l := range f.next() {
				fmt.Println(l)
			}
			return code
		}
		if r.died() {
			fmt.Fprintln(os.Stderr, "error:", errDied)
			return 1
		}
		time.Sleep(200 * time.Millisecond)
	}
}

var dryRunPause = 700 * time.Millisecond

// --dry-run runs this in place of install.sh, the same way: detached, with the passphrase on
// file descriptor 3, the hash on 4 and nothing on stdin. It prints what install.sh would and
// touches nothing.
const pretendInstall = `#!/bin/sh
if read -r anything; then
  echo "error: something arrived on stdin, which has to be empty"
  exit 4
fi
read -r one <&3
exec 3<&-
if [ -z "$one" ] || [ "$PASSPHRASE_FD" != 3 ]; then
  echo "error: the passphrase didn't arrive on file descriptor 3"
  exit 3
fi
read -r hash <&4
exec 4<&-
if [ -z "$hash" ] || [ "$PASSWORD_HASH_FD" != 4 ] || [ -n "$PASSWORD_HASH" ]; then
  echo "error: the password hash didn't arrive on file descriptor 4 alone"
  exit 3
fi
for line in \
  "==> a copy of this output goes to /tmp/ephemeral-install.log" \
  "==> checking that the system builds from these settings" \
  "==> the first time downloads nixpkgs and can sit at 0/N for several minutes" \
  "::stage partition" \
  "==> partitioning (LUKS passphrase next)" \
  "+ cryptsetup -q luksFormat --type luks2 --pbkdf argon2id /dev/disk/by-partlabel/disk-main-luks" \
  "+ mkfs.btrfs /dev/mapper/cryptroot -L nixos -f" \
  "::stage hardware" \
  "==> detecting hardware" \
  "::stage install" \
  "==> installing from /mnt/persist/etc/nixos" \
  "copying path '/nix/store/...-linux-6.18.58' from 'https://cache.nixos.org'..." \
  "building '/nix/store/...-nixos-system-nixos.drv'..." \
  "installing the boot loader..."; do
  sleep "$DRY_RUN_PAUSE"
  echo "$line"
done
if [ "$EPHEMERAL_DRY_RUN_FAIL" = 1 ]; then
  echo "error: builder for '/nix/store/...-nvidia-x11-580.95.05.drv' failed with exit code 2"
  exit 1
fi
if grep -q '"server": true' "$SETTINGS_FILE"; then
  echo "  256 SHA256:Zk3uP0c8aW9v+2QxYq1tR5sN7mLb4Hd6Jf0eKg2nXyI initrd (ED25519)"
fi
echo "done. detach ISO, reboot, unlock LUKS, log in."
`

// the read end of a pipe holding s and a newline, its write end already closed
func filledPipe(s string) (*os.File, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	_, err = io.WriteString(w, s+"\n")
	w.Close()
	if err != nil {
		r.Close()
		return nil, err
	}
	return r, nil
}
