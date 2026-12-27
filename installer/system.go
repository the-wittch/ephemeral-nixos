package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type partition struct {
	Name, FSType, Label string
	Size                uint64
}

type disk struct {
	Path, Name, Tran, Model, Serial string
	Size                            uint64
	InUse                           bool
	// an ISO written to it, like the stick this runs from; refused even when it isn't mounted
	Installer bool
	// "LVM", "ZFS", "RAID", "btrfs" or empty
	Member     string
	Partitions []partition
	// common.sh's disk_identity, when it was listed
	ID string
}

type lsblkDev struct {
	Name        string     `json:"name"`
	Path        string     `json:"path"`
	Type        string     `json:"type"`
	Size        uint64     `json:"size"`
	Tran        *string    `json:"tran"`
	Model       *string    `json:"model"`
	Serial      *string    `json:"serial"`
	FSType      *string    `json:"fstype"`
	UUID        *string    `json:"uuid"`
	Label       *string    `json:"label"`
	PartLabel   *string    `json:"partlabel"`
	Mountpoints []*string  `json:"mountpoints"`
	Children    []lsblkDev `json:"children"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

// in use the way common.sh's disk_in_use sees it: mounted, swap, or under LUKS, LVM or RAID
func inUse(d lsblkDev) bool {
	for _, m := range d.Mountpoints {
		if str(m) != "" {
			return true
		}
	}
	if d.Type == "crypt" || d.Type == "lvm" || strings.HasPrefix(d.Type, "raid") {
		return true
	}
	for _, c := range d.Children {
		if inUse(c) {
			return true
		}
	}
	return false
}

// booted with copytoram, the installer stick isn't mounted, so in use alone misses it
func hasISO(d lsblkDev) bool {
	if str(d.FSType) == "iso9660" {
		return true
	}
	for _, c := range d.Children {
		if hasISO(c) {
			return true
		}
	}
	return false
}

func storageMember(d lsblkDev) string {
	switch f := str(d.FSType); {
	case f == "LVM2_member":
		return "LVM"
	case f == "zfs_member":
		return "ZFS"
	case strings.HasSuffix(f, "_raid_member"):
		return "RAID"
	}
	for _, c := range d.Children {
		if k := storageMember(c); k != "" {
			return k
		}
	}
	return ""
}

// the UUIDs of the btrfs filesystems on a disk; every disk of one that spans several has the same
func btrfsUUIDs(d lsblkDev) map[string]bool {
	out := map[string]bool{}
	if id := str(d.UUID); str(d.FSType) == "btrfs" && id != "" {
		out[id] = true
	}
	for _, c := range d.Children {
		maps.Copy(out, btrfsUUIDs(c))
	}
	return out
}

// A function from scripts/common.sh, run from the screens, so they and install.sh detect and
// identify things with the same code.
func commonSh(scriptsDir, fn string, args ...string) (string, error) {
	out, err := exec.Command("bash", append([]string{"-c", `SCRIPT_DIR=$1; shift; source "$SCRIPT_DIR/common.sh"; "$@"`, "bash", scriptsDir, fn}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// install.sh works out the same line right before erasing, and refuses if it changed
func diskIdentity(scriptsDir, path string) (string, error) {
	return commonSh(scriptsDir, "disk_identity", path)
}

func parseDisks(data []byte) ([]disk, error) {
	var out struct {
		Devices []lsblkDev `json:"blockdevices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	btrfsOn := map[string]int{}
	for _, d := range out.Devices {
		for id := range btrfsUUIDs(d) {
			btrfsOn[id]++
		}
	}
	var disks []disk
	for _, d := range out.Devices {
		// zram is swap in memory, not somewhere to install
		if d.Type != "disk" || strings.HasPrefix(d.Name, "zram") {
			continue
		}
		dk := disk{Path: d.Path, Name: d.Name, Tran: str(d.Tran), Model: str(d.Model), Serial: str(d.Serial), Size: d.Size, InUse: inUse(d), Installer: hasISO(d), Member: storageMember(d)}
		for id := range btrfsUUIDs(d) {
			if dk.Member == "" && btrfsOn[id] > 1 {
				dk.Member = "btrfs"
			}
		}
		for _, p := range d.Children {
			if p.Type != "part" {
				continue
			}
			label := str(p.PartLabel)
			if l := str(p.Label); l != "" {
				label = l
			}
			dk.Partitions = append(dk.Partitions, partition{Name: p.Name, FSType: str(p.FSType), Label: label, Size: p.Size})
		}
		disks = append(disks, dk)
	}
	return disks, nil
}

func listDisks() ([]disk, error) {
	if p := os.Getenv("EPHEMERAL_LSBLK_JSON"); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		return parseDisks(b)
	}
	out, err := exec.Command("lsblk", "-J", "-b", "-o", "NAME,PATH,TYPE,SIZE,TRAN,MODEL,SERIAL,MOUNTPOINTS,FSTYPE,UUID,LABEL,PARTLABEL").Output()
	if err != nil {
		return nil, fmt.Errorf("lsblk: %w", err)
	}
	return parseDisks(out)
}

func humanSize(b uint64) string {
	units := []string{"B", "K", "M", "G", "T"}
	v := float64(b)
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if v >= 100 || i == 0 {
		return fmt.Sprintf("%.0f%s", v, units[i])
	}
	return fmt.Sprintf("%.1f%s", v, units[i])
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func nvidiaGPU(scriptsDir string) (string, bool) {
	name, err := commonSh(scriptsDir, "nvidia_gpu")
	return name, err == nil && name != ""
}

func hasBattery() bool {
	m, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	return len(m) > 0
}

func fingerprintReader(scriptsDir string) (string, bool) {
	name, err := commonSh(scriptsDir, "fingerprint_reader")
	return name, err == nil && name != ""
}

// the firmware only takes new Secure Boot keys in Setup Mode
func setupMode() bool {
	b, err := os.ReadFile("/sys/firmware/efi/efivars/SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c")
	return err == nil && len(b) == 5 && b[4] == 1
}

func memoryGiB() int {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			kb, _ := strconv.Atoi(fields[1])
			return (kb + 512*1024) / (1024 * 1024)
		}
	}
	return 0
}

func isUEFI() bool {
	_, err := os.Stat("/sys/firmware/efi")
	return err == nil
}

// a variable so the tests can point it at a server of their own
var cacheURL = "https://cache.nixos.org/nix-cache-info"

func online() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, cacheURL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errBlocked
	}
	return nil
}

var errBlocked = errors.New("the download server didn't answer as it should")

// Why it isn't online: a line for the welcome screen, and what to do about it. A wrong clock and a
// network with a sign-in page both have a connection, so Connect to Wi-Fi doesn't help.
func offlineReason(err error, now time.Time) (status, fix string) {
	var expired x509.CertificateInvalidError
	var cert *tls.CertificateVerificationError
	switch {
	case errors.As(err, &expired) && expired.Reason == x509.Expired:
		return "The date is wrong: " + now.Format("2 Jan 2006") + ".",
			`Downloads need the right date. Open a shell: sudo date -s "2026-01-31 12:00"`
	case errors.As(err, &cert), errors.Is(err, errBlocked):
		return "Connected, but downloads are blocked.",
			"This network blocks cache.nixos.org, or wants you to sign in first. Try another."
	}
	return "Not connected. Connect to Wi-Fi or plug in a cable.",
		"Connect to the internet first. The install downloads the system."
}

var configTagRe = regexp.MustCompile(`ephemeral-nixos-config/(v[0-9]+\.[0-9]+\.[0-9]+)`)

func configVersion(flakeRoot string) string {
	b, err := os.ReadFile(filepath.Join(flakeRoot, "flake.nix"))
	if err != nil {
		return ""
	}
	if m := configTagRe.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

// device names end up on screen; drop anything that isn't printable
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

// Switches the live console to the keymap the installed system has at its passphrase prompt, made
// the same way: NixOS runs ckbcomp on the layout. kbd's own keymaps have the same names but differ,
// down to y and z for Czech. Returns the layout now active, as keymap names it, or "" when it
// couldn't be switched or has no Latin letters, which the next screens need.
func switchConsoleLayout(layout, variant string, dryRun bool) string {
	if dryRun || os.Getenv("TERM") != "linux" {
		return ""
	}
	// the model and option are services.xserver.xkb's defaults
	keys, err := exec.Command("ckbcomp", "-model", "pc104", "-layout", layout,
		"-option", "terminate:ctrl_alt_bksp", "-variant", variant).Output()
	if err != nil {
		uiLog.Printf("ckbcomp %s: %v", keymap(layout, variant), err)
		return ""
	}
	if !typesLatin(keys) {
		return ""
	}
	load := exec.Command("loadkeys", "-q", "-u", "-")
	load.Stdin = bytes.NewReader(keys)
	if out, err := load.CombinedOutput(); err != nil {
		uiLog.Printf("loadkeys %s: %v: %s", keymap(layout, variant), err, strings.TrimSpace(string(out)))
		return ""
	}
	return keymap(layout, variant)
}

// whether a keymap has an a on some key
func typesLatin(keys []byte) bool {
	return bytes.Contains(keys, []byte("+U+0061 "))
}

// a layout and its variant in words, such as "us (dvorak)"
func keymap(layout, variant string) string {
	if variant == "" {
		return layout
	}
	return layout + " (" + variant + ")"
}

// the install test's memory; the live system is in memory too, so less can run out
const minMemoryGiB = 6

// below this a full install fills up fast, since old generations stay until they're cleaned up
const minDiskSize = 32 << 30
