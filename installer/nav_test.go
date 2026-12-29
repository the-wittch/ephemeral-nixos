package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// A model as the screens start it, on made-up hardware: one usable disk, no NVIDIA card.
func newTestModel(t *testing.T) model {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	disks := filepath.Join(dir, "lsblk.json")
	if err := os.WriteFile(disks, []byte(lsblkSample), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EPHEMERAL_LSBLK_JSON", disks)
	dryRunPause = time.Millisecond

	m := newModel(config{dryRun: true, listsDir: dir, scriptsDir: dir, flakeRoot: dir})
	m.uefi, m.hasGPU, m.hasReader = true, false, false
	m.a.Nvidia, m.a.Fingerprint = "none", false
	online := true
	m.isOnline = &online
	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 36})
	return update(t, m, catalogMsg{apps: []app{
		{ID: "zed", Label: "Zed", Category: "Development"},
		{ID: "docker", Label: "Docker", Category: "Development", Warn: "root-equivalent"},
	}})
}

func update(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(model)
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	tab   = tea.KeyPressMsg{Code: tea.KeyTab}
	up    = tea.KeyPressMsg{Code: tea.KeyUp}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
	left  = tea.KeyPressMsg{Code: tea.KeyLeft}
	right = tea.KeyPressMsg{Code: tea.KeyRight}
	space = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	ctrlU = tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
)

func typed(s string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyExtended, Text: s} }

func press(t *testing.T, m model, keys ...tea.KeyPressMsg) model {
	t.Helper()
	for _, k := range keys {
		m = update(t, m, k)
		// every screen has to draw whatever state a key leaves it in
		_ = m.View().Content
	}
	return m
}

func wantStep(t *testing.T, m model, want stepID) {
	t.Helper()
	if m.step != want {
		t.Fatalf("on %q, want %q (note: %q)", stepName[m.step], stepName[want], m.note)
	}
}

// welcome, disk, desktop, region (four fields), install type
func toInstallType(t *testing.T, m model) model {
	t.Helper()
	m = press(t, m, enter)
	wantStep(t, m, stDisk)
	m = press(t, m, enter)
	wantStep(t, m, stDesktop)
	m = press(t, m, enter)
	wantStep(t, m, stRegion)
	m = press(t, m, enter, enter, enter, enter)
	wantStep(t, m, stType)
	return m
}

func toReviewFromMachine(t *testing.T, m model) model {
	t.Helper()
	wantStep(t, m, stMachine)
	m = press(t, m, enter, enter, enter)
	wantStep(t, m, stServer)
	m = press(t, m, enter)
	wantStep(t, m, stSecrets)
	m = press(t, m, typed("correct horse"), tab, typed("correct horse"), tab, typed("pw"), tab, typed("pw"), enter)
	wantStep(t, m, stReview)
	return m
}

// up leaves the confirmation for the list, from its last line, the disk
func pickReviewLine(t *testing.T, m model, s stepID) model {
	t.Helper()
	m = press(t, m, up)
	for range m.reviewLines() {
		if m.reviewLines()[m.reviewSel].step == s {
			return m
		}
		m = press(t, m, up)
	}
	t.Fatalf("no review line for %q", stepName[s])
	return m
}

func TestFullInstallFlow(t *testing.T) {
	m := newTestModel(t)
	if n := len(m.visible()); n != 10 {
		t.Errorf("without a GPU there should be 10 steps, got %d", n)
	}
	m = toInstallType(t, m)
	m = press(t, m, enter)
	wantStep(t, m, stOptions)
	m = press(t, m, typed("x"))
	if !m.a.Extras {
		t.Error("x should tick extras")
	}
	m = press(t, m, enter)
	wantStep(t, m, stApps)
	m = press(t, m, tab, space, enter)
	m = toReviewFromMachine(t, m)

	if len(m.appChoices()) != 1 || m.appChoices()[0] != "zed" {
		t.Errorf("apps: %v", m.appChoices())
	}
	if m.a.Disk != "/dev/nvme0n1" || m.a.Desktop != "umbriel" || m.a.Profile != "full" {
		t.Errorf("answers: %+v", m.a)
	}
	if m.a.Passphrase != "correct horse" || m.a.Password != "pw" {
		t.Error("secrets weren't kept")
	}
}

func TestBackKeepsAnswers(t *testing.T) {
	m := newTestModel(t)
	m = press(t, m, enter, enter, down, enter)
	wantStep(t, m, stRegion)
	if m.a.Desktop != "plasma" {
		t.Fatalf("desktop: %q", m.a.Desktop)
	}
	m = press(t, m, esc)
	wantStep(t, m, stDesktop)
	if m.choiceCursor(stDesktop) != 1 {
		t.Error("going back should land on the answer already given")
	}
	m = press(t, m, esc, esc)
	wantStep(t, m, stWelcome)
}

func TestSmallSkipsOptionsAndApps(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, down, enter)
	if m.a.Profile != "minimal" || len(m.visible()) != 8 {
		t.Errorf("profile %q, %d steps", m.a.Profile, len(m.visible()))
	}
	m = toReviewFromMachine(t, m)
	m = press(t, m, esc)
	wantStep(t, m, stSecrets)
}

func TestGraphicsOnlyWithNVIDIA(t *testing.T) {
	m := newTestModel(t)
	m.hasGPU, m.gpu, m.a.Nvidia = true, "GeForce RTX 4070 SUPER", "open"
	m = press(t, m, enter, enter, enter)
	wantStep(t, m, stGraphics)
	m = press(t, m, down, enter)
	wantStep(t, m, stRegion)
	if m.a.Nvidia != "legacy" {
		t.Errorf("nvidia: %q", m.a.Nvidia)
	}
}

func TestChangeFromReviewComesBack(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter, enter)
	m = toReviewFromMachine(t, m)

	m = pickReviewLine(t, m, stDesktop)
	m = press(t, m, enter)
	wantStep(t, m, stDesktop)
	m = press(t, m, down, down, enter)
	wantStep(t, m, stReview)
	if m.a.Desktop != "gnome" {
		t.Errorf("desktop: %q", m.a.Desktop)
	}
}

func TestSwitchingToFullFromReviewAsksTheOptions(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, down, enter)
	m = toReviewFromMachine(t, m)

	m = pickReviewLine(t, m, stType)
	m = press(t, m, enter, up, enter)
	wantStep(t, m, stOptions)
	m = press(t, m, enter)
	wantStep(t, m, stReview)
}

func TestInvalidInputStaysPut(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter, enter)
	wantStep(t, m, stMachine)
	m = press(t, m, ctrlU, typed("My Laptop"), enter)
	wantStep(t, m, stMachine)
	m = press(t, m, ctrlU, typed("my-laptop"), enter)
	if m.machineFocus != 1 {
		t.Errorf("enter should move to the next field, got %d", m.machineFocus)
	}
	m = press(t, m, enter, enter, enter)
	wantStep(t, m, stSecrets)

	m = press(t, m, typed("short"), tab, typed("short"), tab, typed("pw"), tab, typed("pw"), enter)
	wantStep(t, m, stSecrets)
	if m.secretFocus != 0 {
		t.Errorf("a short passphrase should send the cursor back to it, got field %d", m.secretFocus)
	}
	m = press(t, m, enter)
	if m.secretFocus != 0 || !strings.Contains(m.problem(), "8 characters") {
		t.Errorf("enter on a short passphrase should stay on it and say why, got field %d, %q", m.secretFocus, m.problem())
	}
	m = press(t, m, ctrlU, typed("long enough"), enter)
	if m.secretFocus != 1 {
		t.Errorf("enter on a good passphrase should move on, got field %d", m.secretFocus)
	}
}

func TestInstallNeedsTheDiskName(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, down, enter)
	m = toReviewFromMachine(t, m)

	m = press(t, m, typed("sda"), enter)
	wantStep(t, m, stReview)
	m = press(t, m, ctrlU, typed("nvme0n1"), enter)
	wantStep(t, m, stInstalling)
	m = waitForEnd(t, m)
	wantStep(t, m, stDone)
	if m.curStep != len(installSteps)-1 {
		t.Errorf("the last step reached was %d", m.curStep)
	}
}

func TestLeavingKeepsTheInstallRunning(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	dryRunPause = 100 * time.Millisecond
	m = press(t, m, down, enter)
	m = toReviewFromMachine(t, m)
	m = press(t, m, typed("nvme0n1"), enter)
	wantStep(t, m, stInstalling)

	next, cmd := m.Update(typed("q"))
	if cmd == nil || cmd() != tea.Quit() || next.(model).quitTo != "shell" {
		t.Fatal("q should quit the screens and leave a shell")
	}
	if !m.run.running() {
		t.Fatal("the install stopped with the screens")
	}

	again := newModel(m.cfg)
	wantStep(t, again, stInstalling)
	if !again.reattached {
		t.Error("a second start should follow the running install")
	}
	again = waitForEnd(t, update(t, again, tea.WindowSizeMsg{Width: 110, Height: 36}))
	wantStep(t, again, stDone)
	if len(again.lines) == 0 || again.lines[0] != "==> a copy of this output goes to /tmp/ephemeral-install.log" {
		t.Errorf("reattaching should read the output from the start, got %q", again.lines)
	}
}

func TestAKilledInstallEndsAsFailed(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	dryRunPause = 100 * time.Millisecond
	m = press(t, m, down, enter)
	m = toReviewFromMachine(t, m)
	m = press(t, m, typed("nvme0n1"), enter)
	wantStep(t, m, stInstalling)
	pid, err := strconv.Atoi(readTrim(m.run.pid))
	if err != nil {
		t.Fatal(err)
	}
	syscall.Kill(-pid, syscall.SIGKILL)
	m = waitForEnd(t, m)
	wantStep(t, m, stFailed)
	if !strings.Contains(m.View().Content, "it was killed") {
		t.Errorf("the screen doesn't say it was killed:\n%s", m.View().Content)
	}
}

func waitForEnd(t *testing.T, m model) model {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for m.step == stInstalling && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		m = update(t, m, tickMsg(time.Now()))
		_ = m.View().Content
	}
	return m
}

func TestOptionFieldsTakeTheCursor(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, down, down, space)
	wantStep(t, m, stOptions)
	if m.optRow() != optAgent || m.a.SSHAgent != "proton-pass" {
		t.Fatalf("one on from the desktop's own SSH agent should be Proton Pass, got %q", m.a.SSHAgent)
	}
	m = press(t, m, down)
	if m.optRow() != optVault || !m.vaultIn.Focused() {
		t.Fatal("Proton Pass should have a vault name field below it")
	}
	m = press(t, m, ctrlU, typed("Work keys"), down, left, left)
	if m.optRow() != optDNS || m.a.DNS != "controld" {
		t.Fatal("two left from the network's DNS should be Control D")
	}
	m = press(t, m, down)
	if m.optRow() != optControlDID || !m.controldIn.Focused() {
		t.Fatal("Control D should have a resolver id field below it")
	}
	m = press(t, m, up, up, up, enter)
	wantStep(t, m, stOptions)
	if m.optRow() != optControlDID || m.problem() == "" {
		t.Fatalf("an empty resolver id should keep the cursor on it and say why, got row %d, %q", m.optRow(), m.problem())
	}
	m = press(t, m, typed("abcd1234"), enter)
	wantStep(t, m, stApps)
	if m.a.Vault != "Work keys" || m.a.ControlDID != "abcd1234" || m.note != "" {
		t.Errorf("vault %q, resolver %q, note %q", m.a.Vault, m.a.ControlDID, m.note)
	}
}

func TestOwnSSHAgentNeedsASocket(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, down, down, left)
	if m.optRow() != optAgent || m.a.SSHAgent != "custom" {
		t.Fatalf("left from the desktop's own should wrap round to Other, got %q", m.a.SSHAgent)
	}
	m = press(t, m, enter)
	wantStep(t, m, stOptions)
	if m.optRow() != optSocket || !m.socketIn.Focused() || m.problem() == "" {
		t.Fatalf("an empty socket should keep the cursor on it and say why, got %q", m.problem())
	}
	m = press(t, m, typed("~/.ssh/agent.sock"), enter)
	wantStep(t, m, stApps)
	if m.a.AgentSocket != "~/.ssh/agent.sock" {
		t.Errorf("socket: %q", m.a.AgentSocket)
	}
}

func TestAppListCanBeRetried(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = update(t, m, catalogMsg{err: errors.New("error: unable to download")})
	m = press(t, m, enter, enter)
	wantStep(t, m, stApps)
	if !strings.Contains(m.problem(), "unable to download") {
		t.Errorf("the reason should show: %q", m.problem())
	}
	next, cmd := m.Update(typed("r"))
	if !next.(model).catalogLoading || cmd == nil {
		t.Error("r should load the list again")
	}
}

var errNoNetwork = errors.New("dial tcp: lookup cache.nixos.org: no such host")

func TestOfflineSaysWhy(t *testing.T) {
	page := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer page.Close()
	// what a sign-in page does to a TLS connection: a certificate that isn't the cache's
	url := cacheURL
	defer func() { cacheURL = url }()
	cacheURL = page.URL
	signIn := online()

	clock := fmt.Errorf("Get: %w", &tls.CertificateVerificationError{Err: x509.CertificateInvalidError{Reason: x509.Expired}})
	for _, c := range []struct {
		err         error
		status, fix string
	}{
		{errNoNetwork, "Not connected", "Connect to the internet first"},
		{signIn, "downloads are blocked", "sign in first"},
		{errBlocked, "downloads are blocked", "sign in first"},
		{clock, "The date is wrong", "sudo date -s"},
	} {
		m := newTestModel(t)
		m.isOnline = nil
		m = update(t, m, onlineMsg{err: c.err})
		if v := m.View().Content; !strings.Contains(v, c.status) {
			t.Errorf("%v should show as %q:\n%s", c.err, c.status, v)
		}
		m = press(t, m, left, enter)
		wantStep(t, m, stWelcome)
		if !strings.Contains(m.note, c.fix) {
			t.Errorf("%v: note %q, want %q", c.err, m.note, c.fix)
		}
	}
}

func TestLittleMemoryIsMentioned(t *testing.T) {
	m := newTestModel(t)
	for gib, want := range map[int]bool{4: true, 6: false, 16: false} {
		m.memGiB = gib
		if got := strings.Contains(m.View().Content, "may run out"); got != want {
			t.Errorf("%d GiB: warned %v", gib, got)
		}
	}
}

func TestWelcomeOfflineOffersWiFi(t *testing.T) {
	m := newTestModel(t)
	m.isOnline = nil
	m = update(t, m, onlineMsg{err: errNoNetwork})
	if welcomeItems[m.listCursor[stWelcome]] != "Connect to Wi-Fi" {
		t.Errorf("offline, the cursor should start on Wi-Fi, got %q", welcomeItems[m.listCursor[stWelcome]])
	}
	m = press(t, m, left, enter)
	wantStep(t, m, stWelcome)
	if m.problem() == "" {
		t.Error("installing offline should say why it can't")
	}
	m = press(t, m, right)
	m = update(t, m, onlineMsg{})
	if m.listCursor[stWelcome] != 0 {
		t.Error("once online, the cursor should move to Install")
	}
}

func TestSecondCopyIsQuietWhileTyping(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, down, enter, enter, enter, enter, enter)
	wantStep(t, m, stSecrets)
	m = press(t, m, typed("correct horse"), enter, typed("correct"))
	if v := m.View().Content; strings.Contains(v, "matches") || strings.Contains(v, "don't match") {
		t.Error("half of the second copy is neither a match nor a mistake yet")
	}
	m = press(t, m, typed(" horse"))
	if !strings.Contains(m.View().Content, "matches") {
		t.Error("the whole second copy should say it matches")
	}
	m = press(t, m, typed("s"))
	if !strings.Contains(m.View().Content, "don't match") {
		t.Error("going past the first copy is a mismatch")
	}
}

func TestOnlyTheNewestConnectionCheckCarriesOn(t *testing.T) {
	m := newTestModel(t)
	m = update(t, m, onlineMsg{err: errNoNetwork})
	m = update(t, m, execDoneMsg{})
	if _, cmd := m.Update(onlineMsg{err: errNoNetwork, round: 0}); cmd != nil {
		t.Error("a check from before nmtui should stop, not start another")
	}
	if _, cmd := m.Update(onlineMsg{err: errNoNetwork, round: 1}); cmd == nil {
		t.Error("the newest check should keep going while offline")
	}
}

func TestLongAppListScrolls(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter)
	wantStep(t, m, stApps)
	var apps []app
	for i := range 40 {
		apps = append(apps, app{ID: fmt.Sprintf("tool%02d", i), Label: fmt.Sprintf("Tool %02d", i), Category: "Terminal", Description: "a terminal tool"})
	}
	m = update(t, m, catalogMsg{apps: apps})
	m = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m = press(t, m, tab)
	for range 30 {
		m = press(t, m, down)
	}
	v := m.View().Content
	if !strings.Contains(v, "Tool 30") || !strings.Contains(v, "more") {
		t.Errorf("the selected app should be on screen with the rest counted:\n%s", v)
	}
	if strings.Contains(v, "Tool 00") {
		t.Error("the top of the list should have scrolled away")
	}
}

func TestEffects(t *testing.T) {
	m := newTestModel(t)
	m.cfg.effects = true
	g = consoleGlyphs
	defer func() { g = pickGlyphs() }()

	if strings.Contains(renderWord(0, 0, true), "E P H E M E R A L") {
		t.Error("the title should start scrambled")
	}
	if !strings.Contains(renderWord(0, wordSpan, true), "E P H E M E R A L   N I X") {
		t.Error("the title should settle")
	}
	if !strings.Contains(renderWord(0, 0, false), "E P H E M E R A L   N I X") {
		t.Error("with effects off the title shouldn't scramble")
	}
	m = press(t, m, typed("e"))
	if m.cfg.effects {
		t.Error("e on the welcome screen should turn effects off")
	}

	m = update(t, m, tea.WindowSizeMsg{Width: 113, Height: 32})
	m = toInstallType(t, m)
	for _, size := range []tea.WindowSizeMsg{{Width: 113, Height: 32}, {Width: 80, Height: 24}} {
		m = update(t, m, size)
		v := ansi.Strip(m.View().Content)
		if !strings.Contains(v, "Ephemeral Nix") || !strings.Contains(v, "· Install type") {
			t.Errorf("no title and step at %dx%d:\n%s", size.Width, size.Height, v)
		}
	}
}

func TestDNSChoiceCycles(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter)
	wantStep(t, m, stOptions)
	m = press(t, m, down, down, down)
	if m.optRow() != optDNS || m.a.DNS != "none" {
		t.Fatalf("the DNS row should start on the network's DNS, got row %d, %q", m.optRow(), m.a.DNS)
	}
	for _, want := range []string{"cloudflare", "quad9", "adguard", "controld"} {
		m = press(t, m, right)
		if m.a.DNS != want {
			t.Fatalf("want %s, got %q", want, m.a.DNS)
		}
	}
	m = press(t, m, space)
	if m.a.DNS != "custom" {
		t.Fatalf("after Control D comes Other, got %q", m.a.DNS)
	}
	m = press(t, m, right)
	if m.a.DNS != "none" {
		t.Fatalf("after Other it wraps to the network's DNS, got %q", m.a.DNS)
	}
	m = press(t, m, right, right, enter)
	wantStep(t, m, stApps)
	if m.a.DNS != "quad9" {
		t.Errorf("got %q", m.a.DNS)
	}
}

func TestSecureBootIsOfferedLast(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter)
	wantStep(t, m, stOptions)
	if rows := m.optRows(); rows[len(rows)-1] != optSecureBoot || m.a.SecureBoot {
		t.Fatalf("Secure Boot should be the last row and start off, got %v, on: %v", rows, m.a.SecureBoot)
	}
	for range m.optRows() {
		if m.optRow() == optSecureBoot {
			break
		}
		m = press(t, m, down)
	}
	m = press(t, m, space)
	if !m.a.SecureBoot {
		t.Fatal("space didn't tick Secure Boot")
	}
	if b, err := m.a.settled().settings.json(); err != nil || !strings.Contains(string(b), `"secureBoot": true`) {
		t.Error("install.sh isn't told about Secure Boot")
	}
	for mode, want := range map[bool]string{false: "isn't in Setup Mode", true: "put in the firmware now"} {
		m.setupMode = mode
		lines, _ := m.viewOptions(100)
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Errorf("with Setup Mode %v the row should say %q", mode, want)
		}
	}
}

func TestOwnDNSServersAreChecked(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, down, down, down, left)
	if m.optRow() != optDNS || m.a.DNS != "custom" {
		t.Fatalf("left from the network's DNS should wrap round to Other, got %q", m.a.DNS)
	}
	m = press(t, m, down)
	if m.optRow() != optCustomDNS || !m.customDNSIn.Focused() {
		t.Fatal("Other should have a servers field below it")
	}
	m = press(t, m, typed("194.242.2.2"), enter)
	wantStep(t, m, stOptions)
	if m.optRow() != optCustomDNS || m.problem() == "" {
		t.Fatalf("a server without #name should keep the cursor on the field and say why, got %q", m.problem())
	}
	m = press(t, m, typed("#dns.mullvad.net 2a07:e340::2#dns.mullvad.net"), enter)
	wantStep(t, m, stApps)
	if len(m.a.CustomDNS) != 2 || m.a.CustomDNS[0] != "194.242.2.2#dns.mullvad.net" {
		t.Errorf("servers: %q", m.a.CustomDNS)
	}
}

func TestAppDefaultsAndDesktops(t *testing.T) {
	m := newTestModel(t)
	m = update(t, m, catalogMsg{apps: []app{
		{ID: "firefox", Label: "Firefox", Category: "Browsers", Default: true},
		{ID: "tweaks", Label: "GNOME Tweaks", Category: "Utilities", Desktops: []string{"gnome"}, Default: true},
		{ID: "discover", Label: "Discover", Category: "Utilities", Desktops: []string{"plasma"}},
		{ID: "zed", Label: "Zed", Category: "Development"},
	}})
	m = toInstallType(t, m)
	m = press(t, m, enter, enter)
	wantStep(t, m, stApps)
	if m.a.Desktop != "umbriel" {
		t.Fatalf("the test expects umbriel, got %q", m.a.Desktop)
	}
	for _, a := range m.appsIn("Utilities") {
		if a.ID == "tweaks" || a.ID == "discover" {
			t.Errorf("%s, for another desktop, is offered on Umbriel", a.Label)
		}
	}

	m = press(t, m, enter)
	if !slices.Equal(m.appChoices(), []string{"firefox"}) {
		t.Errorf("untouched, only the default for this desktop should be picked: %v", m.appChoices())
	}

	m = press(t, m, esc)
	wantStep(t, m, stApps)
	// Browsers comes first, and Firefox is its only app
	m = press(t, m, tab, space, enter)
	if !slices.Equal(m.appChoices(), []string{"-firefox"}) {
		t.Errorf("an unticked default should be saved as -firefox: %v", m.appChoices())
	}
}

func TestAppSearch(t *testing.T) {
	m := newTestModel(t)
	m = update(t, m, catalogMsg{apps: []app{
		{ID: "nmap", Label: "Nmap", Category: "Security testing", Description: "network scanner and service detection"},
		{ID: "bpftune", Label: "bpftune", Category: "System", Description: "tunes network and memory settings"},
		{ID: "xz", Label: "xz", Category: "Utilities", Description: "compress files"},
	}})
	m = toInstallType(t, m)
	m = press(t, m, enter, enter)
	wantStep(t, m, stApps)

	m = press(t, m, typed("/"), typed("scan"))
	if !m.appSearching {
		t.Fatal("/ should open the search")
	}
	if res := m.searchResults(); len(res) != 1 || res[0].ID != "nmap" {
		t.Errorf("scan should only find the scanner, got %+v", res)
	}
	m = press(t, m, tab)
	if !m.picked["nmap"] {
		t.Error("tab should tick the result")
	}
	m = press(t, m, ctrlU, typed("x"))
	if m.picked["xz"] || m.appQuery.Value() != "x" {
		t.Errorf("x is typed into the search, not a tick: query %q", m.appQuery.Value())
	}
	m = press(t, m, ctrlU, typed("network tune"))
	if res := m.searchResults(); len(res) != 1 || res[0].ID != "bpftune" {
		t.Errorf("every word has to match, got %+v", res)
	}

	m = press(t, m, esc)
	wantStep(t, m, stApps)
	if m.appSearching || m.appQuery.Value() != "" {
		t.Error("esc should close the search and stay on the apps")
	}
	m = press(t, m, enter)
	if !slices.Contains(m.appChoices(), "nmap") {
		t.Errorf("the app ticked in the search should be picked: %v", m.appChoices())
	}
}

// A model that isn't a dry run, on a fake common.sh that reads each disk's identity from a file and
// a fake install.sh that only records that it was started.
type fakeDisks struct {
	t   *testing.T
	dir string
}

func newDiskModel(t *testing.T) (model, fakeDisks) {
	t.Helper()
	m := newTestModel(t)
	f := fakeDisks{t, t.TempDir()}
	f.write("common.sh", "disk_identity() { cat \"$SCRIPT_DIR/id-${1##*/}\"; }\n")
	f.write("install.sh", "#!/bin/sh\n[ \"$1\" = --teardown ] || echo \"$DISK_ID\" >>\""+f.dir+"/launches\"\n")
	// hashPassword's
	f.write("mkpasswd", "#!/bin/sh\necho '$y$hash'\n")
	t.Setenv("PATH", f.dir+":"+os.Getenv("PATH"))
	f.identity("first")
	m.cfg.dryRun, m.cfg.scriptsDir = false, f.dir
	m.run = newRunDir(true)
	return m, f
}

func (f fakeDisks) write(name, body string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(body), 0o700); err != nil {
		f.t.Fatal(err)
	}
}

func (f fakeDisks) identity(id string) { f.write("id-nvme0n1", id+"\n") }

func (f fakeDisks) list(json string) {
	f.t.Helper()
	if err := os.WriteFile(os.Getenv("EPHEMERAL_LSBLK_JSON"), []byte(json), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f fakeDisks) launches() string { return readTrim(filepath.Join(f.dir, "launches")) }

func toReview(t *testing.T, m model) model {
	t.Helper()
	m = toInstallType(t, m)
	return toReviewFromMachine(t, press(t, m, down, enter))
}

// what can happen to the disk between picking it and typing its name; none of it may start install.sh
func TestOnlyTheDiskThatWasPickedIsInstalledOn(t *testing.T) {
	gone := strings.NewReplacer("nvme0n1", "nvme1n1").Replace(lsblkSample)
	for name, change := range map[string]func(fakeDisks){
		"another disk under the name": func(f fakeDisks) { f.identity("second") },
		"removed":                     func(f fakeDisks) { f.list(gone); os.Remove(filepath.Join(f.dir, "id-nvme0n1")) },
		"unreadable":                  func(f fakeDisks) { os.Remove(filepath.Join(f.dir, "id-nvme0n1")) },
		"mounted since": func(f fakeDisks) {
			f.list(strings.Replace(lsblkSample, `"mountpoints":[null],"fstype":"ntfs"`, `"mountpoints":["/data"],"fstype":"ntfs"`, 1))
		},
		"other partitions than were shown": func(f fakeDisks) { f.list(strings.Replace(lsblkSample, `"label":"Windows"`, `"label":"Photos"`, 1)) },
		"the list fails":                   func(f fakeDisks) { f.list("lsblk: failed") },
	} {
		t.Run(name, func(t *testing.T) {
			m, f := newDiskModel(t)
			m = toReview(t, m)
			change(f)
			m = press(t, m, typed("nvme0n1"), enter)
			wantStep(t, m, stDisk)
			if m.note == "" {
				t.Error("no word on why the disk has to be picked again")
			}
			// going back without picking doesn't bring the old confirmation back
			m = press(t, m, esc)
			wantStep(t, m, stReview)
			m = press(t, m, enter)
			wantStep(t, m, stReview)
			if name == "other partitions than were shown" {
				if v := onDisk(m.target); !strings.Contains(v, "Photos") || !strings.Contains(m.View().Content, "Photos") {
					t.Errorf("the review still shows %q", v)
				}
			} else {
				m = press(t, m, typed("nvme0n1"), enter)
				wantStep(t, m, stDisk)
			}
			if got := f.launches(); got != "" {
				t.Errorf("install.sh was started for %q", got)
			}
		})
	}
}

func TestTheUnchangedDiskIsInstalledOn(t *testing.T) {
	m, f := newDiskModel(t)
	m = waitForEnd(t, press(t, toReview(t, m), typed("nvme0n1"), enter))
	wantStep(t, m, stDone)
	if got := f.launches(); got != "first" {
		t.Errorf("install.sh was started with identity %q", got)
	}
}

func TestPickingTheNewDiskNeedsItsNameTypedAgain(t *testing.T) {
	m, f := newDiskModel(t)
	m = toReview(t, m)
	f.identity("second")
	m = press(t, m, typed("nvme0n1"), enter)
	wantStep(t, m, stDisk)
	m = press(t, m, enter)
	wantStep(t, m, stReview)
	m = press(t, m, enter)
	wantStep(t, m, stReview)
	if m.confirmIn.Value() != "" || f.launches() != "" {
		t.Fatalf("picking a disk started the install: %q", f.launches())
	}
	m = waitForEnd(t, press(t, m, typed("nvme0n1"), enter))
	wantStep(t, m, stDone)
	if got := f.launches(); got != "second" {
		t.Errorf("install.sh was started with identity %q", got)
	}
}

// the list can be out of date too, and two disks of one model without a serial look the same on it
func TestTheDiskPickedIsTheOneOnTheList(t *testing.T) {
	for name, change := range map[string]func(fakeDisks){
		"another serial":            func(f fakeDisks) { f.list(strings.ReplaceAll(lsblkSample, "S6Z1NX0W123456", "S6Z1NX0W999999")) },
		"the same model, no serial": func(f fakeDisks) { f.identity("second") },
		"mounted since": func(f fakeDisks) {
			f.list(strings.Replace(lsblkSample, `"mountpoints":[null],"fstype":"ntfs"`, `"mountpoints":["/data"],"fstype":"ntfs"`, 1))
		},
		"unreadable": func(f fakeDisks) { os.Remove(filepath.Join(f.dir, "id-nvme0n1")) },
	} {
		t.Run(name, func(t *testing.T) {
			m, f := newDiskModel(t)
			m = press(t, m, enter)
			wantStep(t, m, stDisk)
			change(f)
			m = press(t, m, enter)
			wantStep(t, m, stDisk)
			if m.a.Disk != "" || m.note == "" {
				t.Errorf("picked %q, note %q", m.a.Disk, m.note)
			}
		})
	}
}

func TestTryingAgainChecksTheDiskFirst(t *testing.T) {
	m, f := newDiskModel(t)
	f.write("install.sh", "#!/bin/sh\n[ \"$1\" = --teardown ] || { echo \"$DISK_ID\" >>\""+f.dir+"/launches\"; exit 1; }\n")
	m = waitForEnd(t, press(t, toReview(t, m), typed("nvme0n1"), enter))
	wantStep(t, m, stFailed)
	// the failed try left the disk with other partitions, which is no reason to refuse it
	f.list(strings.Replace(lsblkSample, `"label":"Windows"`, `"label":"nixos"`, 1))
	m = waitForEnd(t, press(t, m, enter))
	wantStep(t, m, stFailed)
	if got := f.launches(); got != "first\nfirst" {
		t.Fatalf("launches: %q", got)
	}
	f.identity("second")
	m = press(t, m, enter)
	wantStep(t, m, stDisk)
	if got := f.launches(); got != "first\nfirst" || m.note == "" {
		t.Errorf("trying again on another disk: launches %q, note %q", got, m.note)
	}
}

func TestTheDiskListCanBeEmpty(t *testing.T) {
	list := func(json string) {
		if err := os.WriteFile(os.Getenv("EPHEMERAL_LSBLK_JSON"), []byte(json), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, json := range map[string]string{
		"no disks":              `{"blockdevices": []}`,
		"none that can be used": strings.Replace(lsblkSample, `"mountpoints":[null],"fstype":"ntfs"`, `"mountpoints":["/data"],"fstype":"ntfs"`, 1),
		"a list that fails":     "lsblk: failed",
	} {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t)
			list(json)
			for range 3 {
				m = press(t, m, enter)
				wantStep(t, m, stDisk)
				m = press(t, m, up, down, enter)
				wantStep(t, m, stDisk)
				if v := m.View().Content; m.a.Disk != "" || !strings.Contains(v, "No disk can be used") && !strings.Contains(v, "Couldn't list the disks") {
					t.Fatalf("picked %q:\n%s", m.a.Disk, v)
				}
				m = press(t, m, esc)
				wantStep(t, m, stWelcome)
			}
			list(lsblkSample)
			m = press(t, m, enter, enter)
			wantStep(t, m, stDesktop)
			if m.a.Disk != "/dev/nvme0n1" {
				t.Errorf("picked %q once there was a disk", m.a.Disk)
			}
		})
	}
}

// Whatever way the picks were changed, the review has to show what install.sh gets.
func TestTheReviewShowsTheAppsThatAreInstalled(t *testing.T) {
	catalog := catalogMsg{apps: []app{
		{ID: "firefox", Label: "Firefox", Category: "Browsers", Default: true},
		{ID: "zed", Label: "Zed", Category: "Development"},
		{ID: "tweaks", Label: "GNOME Tweaks", Category: "Utilities", Desktops: []string{"gnome"}, Default: true},
		{ID: "htop", Label: "htop", Category: "Terminal", Default: true},
	}}
	tick := func(name string) []tea.KeyPressMsg { return []tea.KeyPressMsg{typed("/"), typed(name), tab, enter} }
	edit := func(t *testing.T, m model, s stepID, keys ...tea.KeyPressMsg) model {
		m = pickReviewLine(t, m, s)
		m = press(t, press(t, m, enter), keys...)
		wantStep(t, m, stReview)
		return m
	}
	// back to the install type with esc, then forward again
	retype := func(t *testing.T, m model, key tea.KeyPressMsg) model {
		for m.step != stType {
			m = press(t, m, esc)
		}
		m = press(t, m, key)
		for i := 0; m.step != stReview && i < 20; i++ {
			m = press(t, m, enter)
		}
		wantStep(t, m, stReview)
		return m
	}
	for _, c := range []struct {
		name         string
		picks        []tea.KeyPressMsg
		change       func(*testing.T, model) model
		review, sent string
	}{
		{"untouched", nil, nil, "2: Firefox, htop", "firefox htop"},
		{"one more", tick("zed"), nil, "3: Firefox, Zed, htop", "firefox zed htop"},
		{"a default unticked", tick("firefox"), nil, "1: htop", "-firefox htop"},
		{"unticked from the review, then esc", tick("zed"), func(t *testing.T, m model) model {
			return edit(t, m, stApps, append(tick("zed"), esc)...)
		}, "2: Firefox, htop", "firefox htop"},
		{"unticked from the review, then enter", tick("zed"), func(t *testing.T, m model) model {
			return edit(t, m, stApps, append(tick("zed"), enter)...)
		}, "2: Firefox, htop", "firefox htop"},
		{"another desktop", nil, func(t *testing.T, m model) model {
			return edit(t, m, stDesktop, down, down, enter)
		}, "3: Firefox, GNOME Tweaks, htop", "firefox tweaks htop"},
		{"no desktop", tick("zed"), func(t *testing.T, m model) model {
			m.a.Desktop, m.a.Server = "none", true
			m.a.SSHKeys = []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIexample alice@laptop"}
			return m
		}, "1: htop", "htop"},
		{"the small install", tick("zed"), func(t *testing.T, m model) model {
			return retype(t, m, down)
		}, "", ""},
		{"small, then full again", tick("zed"), func(t *testing.T, m model) model {
			return retype(t, retype(t, m, down), up)
		}, "3: Firefox, Zed, htop", "firefox zed htop"},
		{"the list still loading", nil, func(t *testing.T, m model) model {
			m.catalog, m.catalogLoading = nil, true
			return m
		}, "the defaults, such as Firefox", ""},
		{"the list loaded on the review", nil, func(t *testing.T, m model) model {
			m.catalog, m.catalogLoading = nil, true
			return update(t, m, catalog)
		}, "2: Firefox, htop", "firefox htop"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, f := newDiskModel(t)
			f.write("install.sh", "#!/bin/sh\necho \"$APPS\" >\""+f.dir+"/apps\"\n")
			m = update(t, m, catalog)
			m = press(t, toInstallType(t, m), enter, enter)
			wantStep(t, m, stApps)
			m = toReviewFromMachine(t, press(t, m, append(c.picks, enter)...))
			if c.change != nil {
				m = c.change(t, m)
			}
			shown := ""
			for _, l := range m.reviewLines() {
				if l.label == "APPS" {
					shown = l.value
				}
			}
			m = press(t, m, tab, tab)
			m = waitForEnd(t, press(t, m, typed("nvme0n1"), enter))
			wantStep(t, m, stDone)
			if sent := readTrim(filepath.Join(f.dir, "apps")); shown != c.review || sent != c.sent {
				t.Errorf("the review shows %q, want %q; install.sh got %q, want %q", shown, c.review, sent, c.sent)
			}
		})
	}
}

// after a failed install and Open a shell, or a crash, the screens start at the welcome screen again
func TestInstallClosesWhatTheLastTryLeftOpen(t *testing.T) {
	m := newTestModel(t)
	dir := t.TempDir()
	m.cfg.dryRun, m.cfg.scriptsDir = false, dir
	script := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "install.sh"), []byte("#!/bin/sh\n"+body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	script("echo 'error: /mnt has something on it that the installer did not mount' >&2; exit 1\n")
	m = press(t, m, enter)
	wantStep(t, m, stWelcome)
	if !strings.Contains(m.note, "/mnt has something on it") {
		t.Errorf("note: %q", m.note)
	}
	script("echo \"$*\" >" + dir + "/args\n")
	m = press(t, m, enter)
	wantStep(t, m, stDisk)
	if got := readTrim(filepath.Join(dir, "args")); got != "--teardown" {
		t.Errorf("install.sh was run with %q before listing the disks", got)
	}
}

func TestFailedScreenSaysWhatWentWrongAndWhatChanged(t *testing.T) {
	m := newTestModel(t)
	m.step, m.exitCode = stFailed, 1
	m.lines = []string{
		"error: unable to download 'https://cache.nixos.org/x.narinfo': timed out",
		"==> stopped before changing anything on /dev/vda",
		"  the full output is in /tmp/ephemeral-install.log",
	}
	v := m.View().Content
	if !strings.Contains(v, "unable to download") || !strings.Contains(v, "didn't change the disk") || strings.Contains(v, "formats the disk again") {
		t.Errorf("stopped before partitioning:\n%s", v)
	}
	if m.retryCommand() != "" {
		t.Error("nothing was downloaded to the disk yet, so there's nothing to go on with")
	}
	m.curStep = 3
	m.lines = append(m.lines, "    cd / && sudo nixos-install --no-root-passwd --flake path:/mnt/persist/etc/nixos#nixos")
	if got := m.retryCommand(); got != "sudo nixos-install --no-root-passwd --flake path:/mnt/persist/etc/nixos#nixos" || !strings.Contains(m.View().Content, "keeps what's already downloaded") {
		t.Errorf("a failed build should offer to go on, got %q", got)
	}
	m.curStep = 1
	if v := m.View().Content; !strings.Contains(v, "formats the disk again") || strings.Contains(v, "didn't change the disk") {
		t.Errorf("stopped while partitioning:\n%s", v)
	}
}

func TestLayoutChangeAsksForThePassphraseAgain(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter, enter)
	m = toReviewFromMachine(t, m)

	m = pickReviewLine(t, m, stRegion)
	m = press(t, m, enter)
	wantStep(t, m, stRegion)
	m = press(t, m, enter, enter, enter, enter)
	wantStep(t, m, stReview)
	if m.a.Passphrase == "" {
		t.Fatal("the same layout shouldn't ask again")
	}

	m = pickReviewLine(t, m, stRegion)
	m = press(t, m, enter, ctrlU, typed("de"), enter, enter, enter, enter)
	wantStep(t, m, stSecrets)
	if m.a.Passphrase != "" || m.secretIn[0].Value() != "" {
		t.Error("the passphrase typed on the old layout is still there")
	}
	m = press(t, m, typed("correct horse"), tab, typed("correct horse"), tab, typed("pw"), tab, typed("pw"), enter)
	wantStep(t, m, stReview)
}

func TestUpFromTheConfirmationGoesToTheDisk(t *testing.T) {
	m := newTestModel(t)
	m.disks, _ = listDisks()
	m.step, m.target = stReview, m.disks[0]
	m.a.Disk = m.target.Path
	m.enter()
	m.reviewFocus = 1
	m = press(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	if got := m.reviewLines()[m.reviewSel].label; got != "DISK" || m.reviewFocus != 0 {
		t.Errorf("up from the confirmation is on %s, focus %d", got, m.reviewFocus)
	}
	m = press(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	if got := m.reviewLines()[m.reviewSel].label; got != "SECRETS" {
		t.Errorf("then %s", got)
	}
}

// at 80×24 what to do next is always there, and so is the disk the cursor is on
func TestNothingToChooseFallsOffASmallScreen(t *testing.T) {
	size := tea.WindowSizeMsg{Width: 80, Height: 24}
	m := update(t, newTestModel(t), size)
	m.step, m.a.Server, m.a.SecureBoot = stDone, true, true
	m.lines = []string{"256 SHA256:abcdefghijklmnopqrstuvwxyzabcdefghijklmnopq initrd (ED25519)"}
	if fp := unlockFingerprint(m.lines); fp == "" {
		t.Fatal("no fingerprint, so this isn't the longest screen")
	}
	for _, step := range []stepID{stDone, stFailed} {
		m.step = step
		v := ansi.Strip(m.View().Content)
		if n := strings.Count(v, "\n") + 1; n != size.Height {
			t.Errorf("step %d: %d rows, not %d:\n%s", step, n, size.Height, v)
		}
		for _, it := range m.endItems() {
			if !strings.Contains(v, it) {
				t.Errorf("step %d: no %q in\n%s", step, it, v)
			}
		}
		if step == stFailed && !strings.Contains(v, "To report it") {
			t.Errorf("no way to report it in\n%s", v)
		}
	}
	m.step = stDisk
	disks, err := listDisks()
	if err != nil {
		t.Fatal(err)
	}
	one := disks[0]
	for i := range 16 {
		one.Path = fmt.Sprintf("/dev/sd%c", 'a'+i)
		m.disks = append(m.disks, one)
	}
	for i, d := range m.disks {
		m.listCursor[stDisk] = i
		if v := ansi.Strip(m.View().Content); !strings.Contains(v, g.cursor+" "+d.Path) || !strings.Contains(v, "On "+d.Path+" now") {
			t.Errorf("%s isn't there whole in\n%s", d.Path, v)
		}
	}
}

func TestReviewWontStartWithoutThePassphrase(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = press(t, m, enter, enter, enter)
	m = toReviewFromMachine(t, m)
	m = pickReviewLine(t, m, stRegion)
	m = press(t, m, enter, ctrlU, typed("de"), enter, enter, enter, enter)
	wantStep(t, m, stSecrets)
	// back out of it without typing them
	for m.step != stReview {
		m = press(t, m, esc)
	}
	for _, l := range m.reviewLines() {
		if l.step == stSecrets && l.value != "not set" {
			t.Errorf("the review says %q", l.value)
		}
	}
	if m.reviewFocus == 0 {
		m = press(t, m, tab)
	}
	m = press(t, m, typed("vda"), enter)
	wantStep(t, m, stSecrets)
	m = press(t, m, typed("correct horse"), tab, typed("correct horse"), tab, typed("pw"), tab, typed("pw"), enter)
	wantStep(t, m, stReview)
}

// esc leaves the options without the check enter makes
func TestReviewWontStartWithAnUnfinishedOption(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(*answers)
		want stepID
	}{
		{"Control D without an id", func(a *answers) { a.DNS = "controld" }, stOptions},
		{"own DNS without servers", func(a *answers) { a.DNS = "custom" }, stOptions},
		{"own SSH agent without a socket", func(a *answers) { a.SSHAgent = "custom" }, stOptions},
		{"no desktop and not a server", func(a *answers) { a.Desktop = "none" }, stServer},
		{"the small install, which leaves the options out", func(a *answers) { a.Profile, a.DNS = "minimal", "controld" }, stInstalling},
	} {
		m := toInstallType(t, newTestModel(t))
		m = toReviewFromMachine(t, press(t, m, enter, enter, enter))
		c.set(&m.a)
		if m.reviewFocus == 0 {
			m = press(t, m, tab)
		}
		m = press(t, m, typed("nvme0n1"), enter)
		if m.step != c.want {
			t.Errorf("%s: went to %q, want %q", c.name, stepName[m.step], stepName[c.want])
		}
		if c.want != stInstalling && m.problem() == "" {
			t.Errorf("%s: doesn't say why", c.name)
		}
		if c.want == stInstalling {
			waitForEnd(t, m)
		}
	}
}

func TestLeavingTheOptionsWithEscIsCaughtAtTheReview(t *testing.T) {
	m := toInstallType(t, newTestModel(t))
	m = toReviewFromMachine(t, press(t, m, enter, enter, enter))
	m = press(t, pickReviewLine(t, m, stOptions), enter)
	for m.optRow() != optDNS {
		m = press(t, m, down)
	}
	for m.a.DNS != "controld" {
		m = press(t, m, right)
	}
	m = press(t, m, esc)
	wantStep(t, m, stReview)
	if m.reviewFocus == 0 {
		m = press(t, m, tab)
	}
	m = press(t, m, typed("nvme0n1"), enter)
	wantStep(t, m, stOptions)
	m = press(t, m, enter)
	if m.optRow() != optControlDID {
		t.Errorf("enter should go to the empty field, got row %v", m.optRow())
	}
	m = press(t, m, typed("abcd1234"), enter)
	wantStep(t, m, stReview)
	if m.a.ControlDID != "abcd1234" {
		t.Errorf("resolver id: %q", m.a.ControlDID)
	}
}

func TestPassphraseScreenNamesTheLayout(t *testing.T) {
	for _, c := range []struct{ layout, variant, live, want string }{
		{"us", "", "", ""},
		{"us", "dvorak", "", "can't switch to us (dvorak)"},
		{"us", "dvorak", "us (dvorak)", "types with us (dvorak)"},
		{"de", "", "de", "types with de"},
		{"de", "nodeadkeys", "de", "can't switch to de (nodeadkeys)"},
	} {
		m := newTestModel(t)
		m.a.Layout, m.a.Variant, m.liveLayout = c.layout, c.variant, c.live
		lines, _ := m.viewSecrets(100)
		out := strings.Join(lines, "\n")
		if c.want == "" && strings.Contains(out, "This screen") {
			t.Errorf("plain us needs no line about the layout:\n%s", out)
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%s %s with %q live should say %q:\n%s", c.layout, c.variant, c.live, c.want, out)
		}
	}
}

func TestSmallInstallLeavesTheOptionsOut(t *testing.T) {
	a := defaultAnswers()
	a.SecureBoot, a.Fingerprint, a.DNS = true, true, "quad9"
	a.Extras, a.SSHAgent, a.Apps = true, "proton-pass", []string{"zed"}
	if got := a.reviewed().settled(); !got.SecureBoot || !got.Fingerprint || got.DNS != "quad9" || !got.Extras || got.SSHAgent != "proton-pass" || len(got.Apps) != 1 {
		t.Errorf("the full install lost its options: %+v", got)
	}
	a.Profile = "minimal"
	if got := a.reviewed().settled(); got.SecureBoot || got.Fingerprint || got.DNS != "" || got.Extras || got.SSHAgent != "" || got.Vault != "" || len(got.Apps) != 0 {
		t.Errorf("the small install kept some: %+v", got)
	}
	// picked before going back and choosing no desktop, where the options don't ask
	a.Profile, a.Desktop, a.SSHAgent, a.AgentSocket = "full", "none", "custom", "~/.ssh/agent.sock"
	if got := a.reviewed().settled(); got.SSHAgent != "" || got.AgentSocket != "" {
		t.Errorf("no desktop kept the SSH agent: %+v", got)
	}
}

func TestSwapSizeNeedsAUnit(t *testing.T) {
	for s, ok := range map[string]bool{"4G": true, "8192M": true, "0": false, "16": false, "0G": false, "": false, "4 G": false} {
		if (checkSwapSize(s) == nil) != ok {
			t.Errorf("%q: %v", s, checkSwapSize(s))
		}
	}
}

func TestTypesLatin(t *testing.T) {
	if !typesLatin([]byte("keycode 30 = +U+0061 +U+0041 Control_a\n")) || typesLatin([]byte("keycode 30 = +U+0444 +U+0424\n")) {
		t.Error("a keymap has Latin letters when some key types an a")
	}
}
