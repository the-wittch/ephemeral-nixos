package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPassphraseChecks(t *testing.T) {
	if checkPassphrase("short", "") == nil || checkPassphrase("long enough", "different") == nil {
		t.Error("passphrase checks")
	}
	if checkPassphrase("long enough", "long enough") != nil || checkPassword("x", "x") != nil {
		t.Error("matching secrets should pass")
	}
}

const lsblkSample = `{"blockdevices": [
 {"name":"nvme0n1","path":"/dev/nvme0n1","type":"disk","size":1000204886016,"tran":"nvme","model":"Samsung SSD 990 PRO 1TB","serial":"S6Z1NX0W123456","mountpoints":[null],"fstype":null,"label":null,"partlabel":null,
  "children":[
   {"name":"nvme0n1p1","path":"/dev/nvme0n1p1","type":"part","size":536870912,"tran":null,"model":null,"mountpoints":[null],"fstype":"vfat","label":null,"partlabel":"EFI"},
   {"name":"nvme0n1p2","path":"/dev/nvme0n1p2","type":"part","size":322122547200,"tran":null,"model":null,"mountpoints":[null],"fstype":"ntfs","label":"Windows","partlabel":null}]},
 {"name":"sda","path":"/dev/sda","type":"disk","size":30752636928,"tran":"usb","model":"SanDisk Ultra Fit","mountpoints":[null],"fstype":"iso9660","label":"EPHEMERAL_NIX","partlabel":null,
  "children":[{"name":"sda1","path":"/dev/sda1","type":"part","size":30752636928,"tran":null,"model":null,"mountpoints":["/iso"],"fstype":"iso9660","label":null,"partlabel":null}]},
 {"name":"sdb","path":"/dev/sdb","type":"disk","size":500107862016,"tran":"sata","model":"Old disk","mountpoints":[null],"fstype":null,"label":null,"partlabel":null,
  "children":[{"name":"sdb1","path":"/dev/sdb1","type":"part","size":500106813440,"tran":null,"model":null,"mountpoints":[null],"fstype":"crypto_LUKS","label":null,"partlabel":null,
    "children":[{"name":"cryptroot","path":"/dev/mapper/cryptroot","type":"crypt","size":500090036224,"tran":null,"model":null,"mountpoints":[null],"fstype":"btrfs","label":null,"partlabel":null}]}]},
 {"name":"zram0","path":"/dev/zram0","type":"disk","size":8589934592,"tran":null,"model":null,"mountpoints":["[SWAP]"],"fstype":null,"label":null,"partlabel":null}
]}`

func TestParseDisks(t *testing.T) {
	disks, err := parseDisks([]byte(lsblkSample))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"/dev/nvme0n1": false, "/dev/sda": true, "/dev/sdb": true}
	if len(disks) != len(want) {
		t.Fatalf("got %d disks", len(disks))
	}
	for _, d := range disks {
		if d.InUse != want[d.Path] {
			t.Errorf("%s in use: got %v", d.Path, d.InUse)
		}
	}
	if p := disks[0].Partitions; len(p) != 2 || p[0].Label != "EFI" || p[1].Label != "Windows" {
		t.Errorf("partitions: %+v", p)
	}
	for _, d := range disks {
		if d.Installer != (d.Path == "/dev/sda") {
			t.Errorf("%s installer image: got %v", d.Path, d.Installer)
		}
	}
}

// booted with copytoram, the stick has nothing mounted, but it still can't be picked
func TestUnmountedInstallerStickIsRefused(t *testing.T) {
	disks, err := parseDisks([]byte(strings.ReplaceAll(lsblkSample, `["/iso"]`, `[null]`)))
	if err != nil {
		t.Fatal(err)
	}
	m := model{}
	for _, d := range disks {
		if d.Path == "/dev/sda" && m.diskUsable(d) {
			t.Error("the unmounted installer stick can be picked")
		}
	}
}

func TestStorageMemberIsRefused(t *testing.T) {
	for fstype, want := range map[string]string{"LVM2_member": "LVM", "zfs_member": "ZFS", "linux_raid_member": "RAID", "ntfs": ""} {
		disks, err := parseDisks([]byte(strings.Replace(lsblkSample, `"fstype":"ntfs"`, `"fstype":"`+fstype+`"`, 1)))
		if err != nil {
			t.Fatal(err)
		}
		d := disks[0]
		if d.Member != want {
			t.Errorf("%s: member %q, want %q", fstype, d.Member, want)
		}
		if (model{}).diskUsable(d) != (want == "") {
			t.Errorf("%s: usable %v", fstype, !(want == ""))
		}
	}
}

func TestBtrfsOnSeveralDisksIsRefused(t *testing.T) {
	sample := func(other string) []byte {
		return []byte(`{"blockdevices": [
 {"name":"sda","path":"/dev/sda","type":"disk","size":500107862016,"mountpoints":[null],"fstype":null,"uuid":null,
  "children":[{"name":"sda1","path":"/dev/sda1","type":"part","size":500106813440,"mountpoints":[null],"fstype":"btrfs","uuid":"one"}]},
 {"name":"sdb","path":"/dev/sdb","type":"disk","size":500107862016,"mountpoints":[null],"fstype":"btrfs","uuid":"` + other + `"}]}`)
	}
	for other, want := range map[string]string{"one": "btrfs", "two": ""} {
		disks, err := parseDisks(sample(other))
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range disks {
			if d.Member != want || (model{}).diskUsable(d) != (want == "") {
				t.Errorf("%s beside btrfs %q: member %q, want %q", d.Path, other, d.Member, want)
			}
		}
	}
}

func TestStepOf(t *testing.T) {
	cases := map[string]int{
		"::stage partition":                                1,
		"::stage hardware":                                 2,
		"::stage install":                                  3,
		"==> partitioning (LUKS passphrase next)":          -1,
		"installing the boot loader...":                    4,
		"copying path '/nix/store/x' from 'https://cache'": -1,
	}
	for line, want := range cases {
		if got := stepOf(line); got != want {
			t.Errorf("%q: got %d, want %d", line, got, want)
		}
	}
}

func TestEnvHasNoSecrets(t *testing.T) {
	t.Setenv("PASSWORD_HASH", "$y$inherited")
	a := answers{settings: settings{Disk: "/dev/vda"}, Passphrase: "disk secret", Password: "login secret"}
	b, err := a.settled().settings.json()
	if err != nil || strings.Contains(string(b), "secret") {
		t.Errorf("a secret is in settings.json, or %v:\n%s", err, b)
	}
	for _, kv := range a.settled().env("/run/settings.json") {
		if strings.Contains(kv, "disk secret") || strings.Contains(kv, "login secret") || strings.HasPrefix(kv, "PASSWORD_HASH") {
			t.Errorf("a secret is in the environment: %s", kv)
		}
	}
}

// A scripted install gives install.sh these variables and common.sh writes settings.json from them;
// the screens write it themselves. The same answers have to give the same file, to the byte.
func TestSettingsMatchTheVariables(t *testing.T) {
	variables := func(a answers) []string {
		b := func(v bool) string { return strconv.FormatBool(v) }
		return append(os.Environ(),
			"DISK="+a.Disk, "INSTALL_HOSTNAME="+a.Hostname, "INSTALL_USERNAME="+a.Username,
			"INSTALL_DESKTOP="+a.Desktop, "NVIDIA_DRIVER="+a.Nvidia, "KEYBOARD_LAYOUT="+a.Layout,
			"KEYBOARD_VARIANT="+a.Variant, "LOCALE="+a.Locale, "TIMEZONE="+a.Timezone, "PROFILE="+a.Profile,
			"EXTRAS="+b(a.Extras), "OPENSNITCH="+b(a.OpenSnitch), "SSH_AGENT="+a.SSHAgent, "SSH_AGENT_SOCKET="+a.AgentSocket,
			"PASS_SSH_VAULT="+a.Vault, "CONTROLD_RESOLVER="+a.ControlDID, "ENCRYPTED_DNS="+a.DNS,
			"CUSTOM_DNS="+strings.Join(a.CustomDNS, " "), "FINGERPRINT="+b(a.Fingerprint),
			"SECURE_BOOT="+b(a.SecureBoot), "SERVER="+b(a.Server), "SSH_KEYS="+strings.Join(a.SSHKeys, "\n"),
			"SWAP_SIZE="+a.Swap, "SCRIPTS="+os.Getenv("EPHEMERAL_SCRIPTS"))
	}
	run := func(env []string, code string) string {
		cmd := exec.Command("bash", "-euo", "pipefail", "-c", `source "$SCRIPTS/common.sh"; `+code)
		cmd.Env = env
		var out, problems strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &problems
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s: %v\n%s", code, err, problems.String())
		}
		return out.String()
	}
	everything := func(a *answers) {
		a.Hostname, a.Username, a.Swap, a.Timezone = "my-laptop", "alice", "16G", "Europe/Berlin"
		a.Desktop, a.Nvidia, a.Layout, a.Variant, a.Locale = "gnome", "open", "de", "nodeadkeys", "de_DE.UTF-8"
		a.Extras, a.Fingerprint, a.SecureBoot, a.Server = true, true, true, true
		a.SSHAgent = "proton-pass"
		a.Vault = "Work & <keys> für alle"
		a.SSHKeys = []string{`ssh-ed25519 AAAAC3 alice's "old" <laptop> \ $HOME ${x}`, "ssh-rsa AAAAB3 b"}
	}
	for name, change := range map[string]func(*answers){
		"the defaults": func(*answers) {},
		"everything":   everything,
		"custom DNS": func(a *answers) {
			a.DNS, a.CustomDNS = "custom", []string{"194.242.2.2#dns.mullvad.net", "2a07:e340::2#dns.mullvad.net"}
		},
		"a provider, with servers left from before": func(a *answers) { a.DNS, a.CustomDNS = "quad9", []string{"1.1.1.1#one"} },
		"Control D":                     func(a *answers) { a.DNS, a.ControlDID = "controld", "abcd1234" },
		"no desktop":                    func(a *answers) { a.Desktop, a.Server, a.SSHKeys = "none", true, []string{"ssh-ed25519 AAAAC3"} },
		"keys left from before":         func(a *answers) { a.SSHKeys = []string{"ssh-ed25519 AAAAC3"} },
		"an SSH agent of your own":      func(a *answers) { a.SSHAgent, a.AgentSocket = "custom", "~/.ssh/agent.sock" },
		"Bitwarden, with a socket left": func(a *answers) { a.SSHAgent, a.AgentSocket = "bitwarden", "~/.ssh/agent.sock" },
		"an app's agent, no desktop": func(a *answers) {
			a.Desktop, a.Server, a.SSHKeys, a.SSHAgent = "none", true, []string{"ssh-ed25519 AAAAC3"}, "1password"
		},
		"no OpenSnitch":                 func(a *answers) { a.OpenSnitch = false },
		"small, with everything ticked": func(a *answers) { everything(a); a.Profile, a.DNS, a.ControlDID = "minimal", "controld", "abcd1234" },
	} {
		t.Run(name, func(t *testing.T) {
			a := defaultAnswers()
			a.Disk = "/dev/disk/by-id/nvme-Samsung_SSD"
			change(&a)
			want := run(variables(a), "settle_answers; write_settings")
			s := a.settled()
			got, err := s.settings.json()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Errorf("the screens write\n%s\nand the variables give\n%s", got, want)
			}
			// and install.sh reads back what it needs from it
			file := filepath.Join(t.TempDir(), "settings.json")
			os.WriteFile(file, got, 0o600)
			read := run(append(os.Environ(), "FILE="+file, "SCRIPTS="+os.Getenv("EPHEMERAL_SCRIPTS")),
				`read_settings "$FILE"; printf '%s|' "$DISK" "$INSTALL_USERNAME" "$SWAP_SIZE" "$KEYBOARD_LAYOUT" "$KEYBOARD_VARIANT" "$SECURE_BOOT" "$SERVER"`)
			if want := strings.Join([]string{a.Disk, a.Username, a.Swap, a.Layout, a.Variant, strconv.FormatBool(a.SecureBoot), strconv.FormatBool(a.Server), ""}, "|"); read != want {
				t.Errorf("install.sh read %s, want %s", read, want)
			}
		})
	}
}

// usePassSshAgent and PASS_SSH_AGENT are from before config 7.2.0
func TestOldPassAgentAnswers(t *testing.T) {
	for given, want := range map[string]string{
		`"usePassSshAgent":true`:                         "proton-pass",
		`"usePassSshAgent":false`:                        "desktop",
		`"usePassSshAgent":true,"sshAgent":"bitwarden"`:  "bitwarden",
		`"sshAgent":"custom","sshAgentSocket":"/run/a"`:  "custom",
		`"usePassSshAgent":"true"`:                       "",
		`"sshAgent":"custom"`:                            "",
		`"sshAgent":"keepassxc"`:                         "",
		`"sshAgent":"proton-pass","passSshVault":"a\"b"`: "",
	} {
		file := filepath.Join(t.TempDir(), "answers.json")
		os.WriteFile(file, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw",`+given+`}`), 0o600)
		a, err := readAnswers(file)
		if want == "" && err == nil {
			t.Errorf("%s should be refused", given)
		}
		if want != "" && (err != nil || a.SSHAgent != want) {
			t.Errorf("%s gives %q, %v; want %q", given, a.SSHAgent, err, want)
		}
	}
	for vars, want := range map[string]string{
		"PASS_SSH_AGENT=true":                     "proton-pass Personal",
		"PASS_SSH_AGENT=false":                    "desktop Personal",
		"PASS_SSH_AGENT=true SSH_AGENT=1password": "1password Personal",
		"PASS_SSH_AGENT=yes":                      "",
		"SSH_AGENT=custom":                        "",
		"SSH_AGENT=keepassxc":                     "",
	} {
		cmd := exec.Command("bash", "-euo", "pipefail", "-c", `source "$SCRIPTS/common.sh"; settle_answers; echo "$SSH_AGENT $PASS_SSH_VAULT"`)
		cmd.Env = append(os.Environ(), "PASS_SSH_VAULT=", "PROFILE=full", "INSTALL_DESKTOP=gnome", "FINGERPRINT=false", "SECURE_BOOT=false", "SERVER=false", "SCRIPTS="+os.Getenv("EPHEMERAL_SCRIPTS"))
		cmd.Env = append(cmd.Env, strings.Fields(vars)...)
		out, err := cmd.Output()
		if got := strings.TrimSpace(string(out)); (want == "") != (err != nil) || got != want {
			t.Errorf("%s gives %q, %v; want %q", vars, got, err, want)
		}
	}
}

// the vault is asked for whichever variable picked Proton Pass
func TestVaultIsAskedFor(t *testing.T) {
	for _, agent := range []string{"PASS_SSH_AGENT=true", "SSH_AGENT=proton-pass"} {
		cmd := exec.Command("bash", "-euo", "pipefail", "-c", `source "$SCRIPTS/common.sh"
			source <(sed -n '/^ask_settings()/,/^}/p' "$SCRIPTS/install.sh")
			ask_settings >/dev/null; settle_answers; echo "$SSH_AGENT $PASS_SSH_VAULT"`)
		cmd.Env = append(os.Environ(), agent, "PASS_SSH_VAULT=", "SCRIPTS="+os.Getenv("EPHEMERAL_SCRIPTS"),
			"PROFILE=full", "INSTALL_DESKTOP=gnome", "NVIDIA_DRIVER=none", "KEYBOARD_LAYOUT=us", "LOCALE=en_US.UTF-8",
			"EXTRAS=false", "OPENSNITCH=true", "ENCRYPTED_DNS=none", "FINGERPRINT=false", "SECURE_BOOT=false", "SERVER=false")
		cmd.Stdin = strings.NewReader("Work\n")
		out, err := cmd.Output()
		if got := strings.TrimSpace(string(out)); err != nil || got != "proton-pass Work" {
			t.Errorf("%s gives %q, %v", agent, got, err)
		}
	}
}

func TestParseXKB(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "base.lst")
	os.WriteFile(p, []byte("! layout\n  us              English (US)\n  de              German\n\n! variant\n  nodeadkeys      de: German (no dead keys)\n  intl            us: English (US, intl.)\n"), 0o644)
	if l := parseXKB(p, "layout", ""); len(l) != 2 || l[1].Code != "de" || l[1].Desc != "German" {
		t.Errorf("layouts: %+v", l)
	}
	if v := parseXKB(p, "variant", "de"); len(v) != 1 || v[0].Code != "nodeadkeys" || v[0].Desc != "German (no dead keys)" {
		t.Errorf("variants: %+v", v)
	}
}

func TestParseLogo(t *testing.T) {
	rows := parseLogo(" \x1b[38;2;126;186;228m@\x1b[38;2;82;119;195m#\x1b[0m\n.")
	if len(rows) != 2 || len(rows[0]) != 3 || rows[0][1].ch != "@" || rows[0][1].r != 126 || rows[1][0].ch != "." {
		t.Errorf("logo: %+v", rows)
	}
}

func TestParseCatalog(t *testing.T) {
	apps, err := parseCatalog([]byte(`{"zed":{"label":"Zed","category":"Development","description":"fast code editor","flatpak":null,"warn":null,"unfree":false},
		"docker":{"label":"Docker","category":"Development","description":"the real Docker","flatpak":null,"warn":"root-equivalent","unfree":false}}`))
	if err != nil || len(apps) != 2 || apps[0].Label != "Docker" || apps[0].Warn != "root-equivalent" {
		t.Errorf("catalog: %+v %v", apps, err)
	}
}

func TestReadAnswers(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`{"hostname":"installtest","username":"alice","diskDevice":"/dev/vda","swapSize":"1G",
		"timeZone":"UTC","desktop":"gnome","profile":"full","nvidia":"none","keyboardLayout":"us","keyboardVariant":"",
		"locale":"en_US.UTF-8","extras":false,"laptop":false,"fingerprint":false,"useOpenSnitch":true,
		"useControlD":false,"usePassSshAgent":false,"apps":["glow"],"passphrase":"correct horse","password":"pw"}`), 0o600)
	a, err := readAnswers(good)
	if err != nil {
		t.Fatal(err)
	}
	if a.Disk != "/dev/vda" || a.Hostname != "installtest" || len(a.Apps) != 1 || !a.OpenSnitch {
		t.Errorf("answers: %+v", a)
	}

	if a.DNS != "none" {
		t.Errorf("encryptedDns should default to none, got %q", a.DNS)
	}
	both := filepath.Join(dir, "both.json")
	os.WriteFile(both, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","controldResolver":"abcd1234","encryptedDns":"quad9"}`), 0o600)
	if _, err := readAnswers(both); err == nil || !strings.Contains(err.Error(), "Control D") {
		t.Errorf("Control D and encryptedDns together should be refused, got %v", err)
	}
	for name, given := range map[string]string{
		"the id alone":                   `"controldResolver":"abcd1234"`,
		"with encryptedDns":              `"controldResolver":"abcd1234","encryptedDns":"controld"`,
		"an old file's useControlD":      `"controldResolver":"abcd1234","useControlD":true`,
		"an old file with none and true": `"controldResolver":"abcd1234","useControlD":true,"encryptedDns":"none"`,
	} {
		file := filepath.Join(dir, "controld.json")
		os.WriteFile(file, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw",`+given+`}`), 0o600)
		a, err := readAnswers(file)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, err := a.settled().settings.json()
		if err != nil || !strings.Contains(string(got), `"encryptedDns": "controld"`) || strings.Contains(string(got), "useControlD") {
			t.Errorf("%s wrote %s %v", name, got, err)
		}
	}
	noID := filepath.Join(dir, "noid.json")
	os.WriteFile(noID, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","encryptedDns":"controld"}`), 0o600)
	if _, err := readAnswers(noID); err == nil || !strings.Contains(err.Error(), "controldResolver") {
		t.Errorf("Control D without an id should be refused, got %v", err)
	}
	noServers := filepath.Join(dir, "noservers.json")
	os.WriteFile(noServers, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","encryptedDns":"custom","customDns":["194.242.2.2"]}`), 0o600)
	if _, err := readAnswers(noServers); err == nil || !strings.Contains(err.Error(), "customDns") {
		t.Errorf("a custom server without #name should be refused, got %v", err)
	}
	unknown := filepath.Join(dir, "unknown.json")
	os.WriteFile(unknown, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","encryptedDns":"google"}`), 0o600)
	if _, err := readAnswers(unknown); err == nil || !strings.Contains(err.Error(), "encryptedDns") {
		t.Errorf("an unknown provider should be refused, got %v", err)
	}

	typo := filepath.Join(dir, "typo.json")
	os.WriteFile(typo, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","useOpenSnitc":false}`), 0o600)
	if _, err := readAnswers(typo); err == nil || !strings.Contains(err.Error(), "useOpenSnitc isn't a key") {
		t.Errorf("a misspelled key should be refused by name, got %v", err)
	}
	later := filepath.Join(dir, "later.json")
	os.WriteFile(later, []byte(`{"diskDevice":"/dev/vda","passphrase":"correct horse","password":"pw","useTailscale":true}`), 0o600)
	if _, err := readAnswers(later); err == nil || !strings.Contains(err.Error(), "useTailscale isn't set by the installer") {
		t.Errorf("a setting the installer doesn't set should be refused, got %v", err)
	}

	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`{"hostname":"My Laptop","diskDevice":"/dev/vda","passphrase":"short","password":"pw"}`), 0o600)
	_, err = readAnswers(bad)
	if err == nil || !strings.Contains(err.Error(), "hostname") || !strings.Contains(err.Error(), "passphrase") {
		t.Errorf("want hostname and passphrase errors, got %v", err)
	}
}

func TestFollower(t *testing.T) {
	p := filepath.Join(t.TempDir(), "output")
	f := follower{path: p}
	os.WriteFile(p, []byte("==> partitioning\npart"), 0o600)
	if got := f.next(); len(got) != 1 || got[0] != "==> partitioning" {
		t.Errorf("first read: %q", got)
	}
	fh, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	fh.WriteString("ial line\n\x1b[1mbold\x1b[0m\n")
	fh.Close()
	if got := f.next(); len(got) != 2 || got[0] != "partial line" || got[1] != "bold" {
		t.Errorf("second read: %q", got)
	}
}

func TestHeadlessDryRun(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dryRunPause = time.Millisecond
	a := defaultAnswers()
	a.Disk, a.ConfirmDisk, a.Passphrase, a.Password = "/dev/vda", "vda", "correct horse", "pw"
	if code := runHeadless(config{dryRun: true}, a); code != 0 {
		t.Errorf("dry run exited %d", code)
	}
	t.Setenv("EPHEMERAL_DRY_RUN_FAIL", "1")
	if code := runHeadless(config{dryRun: true}, a); code != 1 {
		t.Errorf("failing dry run exited %d", code)
	}
}

func TestDryRunNeedsThePassphrase(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dryRunPause = time.Millisecond
	a := defaultAnswers()
	a.Disk, a.ConfirmDisk, a.Password = "/dev/vda", "vda", "pw"
	if code := runHeadless(config{dryRun: true}, a); code != 3 {
		t.Errorf("an empty passphrase should reach the script empty and fail it, got %d", code)
	}
}

func TestHeadlessNeedsTheDiskNamed(t *testing.T) {
	if err := headlessReady(answers{settings: settings{Disk: "/dev/vda"}}); err == nil {
		t.Error("answers without confirmDisk were accepted")
	}
	if err := headlessReady(answers{settings: settings{Disk: "/dev/vda"}, ConfirmDisk: "sda"}); err == nil {
		t.Error("confirmDisk naming another disk was accepted")
	}
	if err := headlessReady(answers{settings: settings{Disk: "/dev/vda"}, ConfirmDisk: "vda"}); err != nil {
		t.Errorf("confirmDisk vda for /dev/vda: %v", err)
	}
}

func TestOnlyOneInstallAtATime(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	r := newRunDir(true)
	os.MkdirAll(r.dir, 0o700)
	os.WriteFile(r.pid, []byte(strconv.Itoa(os.Getpid())), 0o600)
	os.WriteFile(r.out, []byte("==> the other one\n"), 0o600)
	if err := launch(config{dryRun: true}, r, defaultAnswers()); err == nil {
		t.Error("a second install started while one was running")
	}
	if got := readTrim(r.out); got != "==> the other one" {
		t.Errorf("the running install's output was replaced: %q", got)
	}
}

func TestDied(t *testing.T) {
	r := runDir{dir: t.TempDir()}
	r.pid, r.status = filepath.Join(r.dir, "pid"), filepath.Join(r.dir, "status")
	if r.died() {
		t.Error("died with nothing started")
	}
	// a pid no process has
	os.WriteFile(r.pid, []byte("2147483646"), 0o600)
	if !r.died() {
		t.Error("an install that's gone without a status didn't count as died")
	}
	// a full /run leaves the status empty
	os.WriteFile(r.status, nil, 0o600)
	if !r.died() {
		t.Error("an install that couldn't write its status didn't count as died")
	}
	os.WriteFile(r.status, []byte("1\n"), 0o600)
	if r.died() {
		t.Error("an install that wrote its status counted as died")
	}
}

func TestTheReviewNamesTheDiskBySerialAndSaysWhatsOnIt(t *testing.T) {
	disks, err := parseDisks([]byte(lsblkSample))
	if err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t)
	m.target, m.a.Disk = disks[0], disks[0].Path
	lines := m.reviewLines()
	if last := lines[len(lines)-1]; last.label != "DISK" || last.step != stDisk {
		t.Fatalf("the disk isn't the last line, next to where its name is typed: %+v", last)
	}
	said := strings.Join(m.diskLines(70), "\n")
	for _, want := range []string{"serial S6Z1NX0W123456", "2 partitions, all erased: EFI 512M vfat, Windows 300G ntfs"} {
		if !strings.Contains(said, want) {
			t.Fatalf("no %q in\n%s", want, said)
		}
	}
	// a disk without a serial doesn't get an empty one, and one with nothing on it says so
	m.target = disk{Path: "/dev/vda", Model: "QEMU disk", Size: 32 << 30}
	m.a.Disk = "/dev/vda"
	said = strings.Join(m.diskLines(70), "\n")
	if strings.Contains(said, "serial") || !strings.Contains(said, "no partitions") {
		t.Fatalf("an empty disk:\n%s", said)
	}
}

// The longest type lsblk names is an encrypted partition's, which an earlier install leaves.
func TestAPartitionsTypeAndNameStayApart(t *testing.T) {
	m := newTestModel(t)
	m.disks = []disk{{Path: "/dev/vda", Size: 64 << 30, Partitions: []partition{{Name: "vda2", Label: "disk-main-luks", Size: 63 << 30, FSType: "crypto_LUKS"}}}}
	m.step = stDisk
	m = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if v := ansi.Strip(m.View().Content); !strings.Contains(v, "crypto_LUKS  disk-main-luks  ") {
		t.Errorf("the columns run together in\n%s", v)
	}
}

// On the smallest screen, with everything there is to review and a dry run's line under it, the
// settings scroll and what's erased is still there whole.
func TestTheReviewNeverCutsTheDisk(t *testing.T) {
	m := newTestModel(t)
	m.hasGPU, m.a.Nvidia, m.a.Profile, m.a.Server = true, "open", "full", true
	m.a.Disk = "/dev/nvme10n1"
	m.target = disk{Path: m.a.Disk, Model: "Samsung SSD 990 PRO with Heatsink 4TB", Serial: strings.Repeat("S7KH", 8) + "END", Size: 4 << 40}
	for i := range 12 {
		m.target.Partitions = append(m.target.Partitions, partition{Name: "p" + itoa(i), Label: "A long label " + itoa(i), Size: 1 << 30, FSType: "ntfs"})
	}
	m.step = stReview
	for _, size := range [][2]int{{80, 24}, {81, 30}, {200, 60}} {
		m = update(t, m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for sel := range m.reviewLines() {
			m.reviewFocus, m.reviewSel = 0, sel
			v := ansi.Strip(m.View().Content)
			for _, want := range []string{"ERASES ALL OF /dev/nvme10n1", m.target.Model, "4T", m.target.Serial, "12 partitions, all erased", "Type nvme10n1 to erase it", "Dry run", m.reviewLines()[sel].label} {
				if want != "DISK" && !strings.Contains(v, want) {
					t.Fatalf("%v, line %d: no %q in\n%s", size, sel, want, v)
				}
			}
			if n := strings.Count(v, "\n") + 1; n != size[1] {
				t.Fatalf("%v: %d rows", size, n)
			}
		}
	}

}
