package main

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type reviewLine struct {
	label, value string
	step         stepID
}

func (m model) reviewLines() []reviewLine {
	lines := []reviewLine{{"DESKTOP", m.labelFor(stDesktop), stDesktop}}
	if m.hasGPU {
		gfx := "NVIDIA's " + m.a.Nvidia + " driver"
		if m.a.Nvidia == "none" {
			gfx = "NVIDIA card, on the open-source nouveau driver"
		}
		lines = append(lines, reviewLine{"GRAPHICS", gfx, stGraphics})
	}
	region := m.a.Layout
	if m.a.Variant != "" {
		region += " (" + m.a.Variant + ")"
	}
	lines = append(lines, reviewLine{"REGION", region + " · " + m.a.Locale + " · " + m.a.Timezone, stRegion})
	if m.a.Profile == "full" {
		var opts []string
		if m.a.Extras {
			opts = append(opts, "extras")
		}
		if m.a.OpenSnitch && m.a.Desktop != "none" {
			opts = append(opts, "OpenSnitch")
		}
		switch m.a.reviewed().settled().SSHAgent {
		case "":
		case "proton-pass":
			opts = append(opts, "Proton Pass SSH agent ("+m.a.Vault+")")
		case "custom":
			opts = append(opts, "SSH agent at "+m.a.AgentSocket)
		default:
			opts = append(opts, agentChoices()[choiceOf(agentChoices(), m.a.SSHAgent)].label+" SSH agent")
		}
		switch i := m.a.dnsChoice(); {
		case m.a.DNS == "custom":
			opts = append(opts, "DNS over TLS to "+strings.Join(m.a.CustomDNS, ", "))
		case i > 0:
			opts = append(opts, dnsChoices()[i].label+" DNS")
		}
		if m.a.Fingerprint {
			opts = append(opts, "fingerprint login")
		}
		if m.a.SecureBoot {
			opts = append(opts, "Secure Boot")
		}
		v := "Full"
		if len(opts) > 0 {
			v += ", with " + strings.Join(opts, ", ")
		}
		lines = append(lines, reviewLine{"INSTALL", v, stOptions})
		apps := "none"
		var names []string
		chosen := m.appChoices()
		for _, a := range m.catalog {
			if slices.Contains(chosen, a.ID) {
				names = append(names, a.Label)
			}
		}
		if len(names) > 0 {
			apps = itoa(len(names)) + ": " + strings.Join(names, ", ")
		} else if len(m.catalog) == 0 && m.a.Desktop != "none" {
			apps = "the defaults, such as Firefox"
		}
		lines = append(lines, reviewLine{"APPS", apps, stApps})
	} else {
		lines = append(lines, reviewLine{"INSTALL", "Small; the rest later with ephemeral setup", stType})
	}
	lines = append(lines,
		reviewLine{"MACHINE", m.a.Hostname + " · " + m.a.Username + " · " + m.a.Swap + " swap", stMachine},
	)
	secrets := "disk passphrase and login password set"
	if m.a.Passphrase == "" || m.a.Password == "" {
		secrets = "not set"
	}
	server := "no"
	if m.a.Server {
		keys := itoa(len(m.a.SSHKeys)) + " key"
		if len(m.a.SSHKeys) != 1 {
			keys += "s"
		}
		server = "SSH with " + keys + ", unlocked over SSH after a reboot"
	}
	lines = append(lines,
		reviewLine{"SERVER", server, stServer},
		reviewLine{"SECRETS", secrets, stSecrets},
		// last, next to where its name is typed; diskLines draws it
		reviewLine{"DISK", m.a.Disk, stDisk},
	)
	return lines
}

// the serial tells apart two disks of the same model and size
func serial(d disk) string {
	if d.Serial == "" {
		return ""
	}
	return "  serial " + d.Serial
}

// The disk to erase, in full: a long name goes on another line rather than being cut. Only the
// list of what's on it is, after it says that all of it is erased.
func (m model) diskLines(w int) []string {
	d := m.target
	wrap := func(s string) []string {
		return strings.Split(lipgloss.NewStyle().Width(w).Render(strings.TrimSpace(s)), "\n")
	}
	id := strings.TrimSpace(d.Model+"  "+humanSize(d.Size)) + serial(d)
	if lipgloss.Width(id) > w {
		id = strings.Replace(id, "  serial ", "\nserial ", 1)
	}
	out := wrap(id)
	on := wrap(onDisk(d))
	if len(on) > 2 {
		on = []string{on[0], truncate(strings.TrimSpace(on[1])+strings.Repeat(" ", w), w)}
	}
	out = append(out, on...)
	return append(out, wrap("It becomes a 1G boot partition; the rest is encrypted, with "+m.a.Swap+" of swap.")...)
}

func (m model) keyReview(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	lines := m.reviewLines()
	switch k.String() {
	case "tab", "shift+tab":
		m.reviewFocus = 1 - m.reviewFocus
		if m.reviewFocus == 1 {
			return m, m.confirmIn.Focus()
		}
		m.confirmIn.Blur()
		return m, nil
	case "up":
		if m.reviewFocus == 1 {
			// the disk, right above it
			m.reviewSel = len(lines) - 1
		} else if m.reviewSel > 0 {
			m.reviewSel--
		}
		m.reviewFocus = 0
		m.confirmIn.Blur()
		return m, nil
	case "down":
		if m.reviewFocus == 0 && m.reviewSel < len(lines)-1 {
			m.reviewSel++
			return m, nil
		}
		m.reviewFocus = 1
		return m, m.confirmIn.Focus()
	case "enter":
		if m.reviewFocus == 0 {
			m.editing = true
			return m, m.goTo(lines[m.reviewSel].step)
		}
		// emptied by a change of keyboard layout, and left with esc
		if m.a.Passphrase == "" || m.a.Password == "" {
			m.editing = true
			cmd := m.goTo(stSecrets)
			m.note = "The disk passphrase and login password have to be typed again."
			return m, cmd
		}
		if m.a.optionsUnanswered() {
			m.editing = true
			cmd := m.goTo(stOptions)
			m.note = "An option here still needs filling in. Enter shows which one."
			return m, cmd
		}
		if m.a.serverUnanswered() {
			m.editing = true
			cmd := m.goTo(stServer)
			m.note = "A server needs at least one SSH key, or nobody can log in."
			return m, cmd
		}
		if m.confirmIn.Value() != filepath.Base(m.a.Disk) {
			m.note = "Type " + filepath.Base(m.a.Disk) + " exactly to erase it."
			return m, nil
		}
		if now, err := m.observe(m.a.Disk); err != nil {
			return m.chooseAgain(err.Error())
		} else if !reflect.DeepEqual(now, m.target) {
			return m.chooseAgain(m.a.Disk + " isn't the disk shown here any more. Nothing was changed; choose again.")
		}
		return m.startInstall()
	}
	if m.reviewFocus == 1 {
		var cmd tea.Cmd
		m.confirmIn, cmd = m.confirmIn.Update(k)
		return m, cmd
	}
	return m, nil
}

func (m model) viewReview(w int) ([]string, string) {
	head := append(m.header(w), sBold.Render("Check everything.")+" "+sSub.Render("Nothing has been written yet. Pick a line to change it."))
	lines := m.reviewLines()
	settings, last := lines[:len(lines)-1], len(lines)-1
	mark := func(on bool) string {
		if on {
			return sAccent.Render(" " + g.cursor + " ")
		}
		return "   "
	}

	onDisk := m.reviewFocus == 0 && m.reviewSel == last
	name := filepath.Base(m.a.Disk)
	erase := []string{"", mark(onDisk) + sRed.Bold(true).Render(g.warn+" ERASES ALL OF "+m.a.Disk)}
	if onDisk {
		erase[1] += "   " + sDim.Render("enter to change")
	}
	for _, l := range m.diskLines(w - 5) {
		erase = append(erase, "     "+sText.Render(l))
	}
	prompt := sText.Render("Type ") + sRed.Bold(true).Render(name) + sText.Render(" to erase it and install:  ")
	if len(head)+len(settings)+len(erase)+4 <= m.bodyRows() {
		erase = append(erase, "")
	}
	erase = append(erase, mark(m.reviewFocus == 1)+prompt+m.confirmIn.View())
	if m.cfg.dryRun {
		erase = append(erase, sYellow.Render("   Dry run: install.sh won't run."))
	}

	// the disk and the confirmation are always there; the settings scroll when they don't fit
	room := max(m.bodyRows()-len(head)-len(erase), 0)
	if len(settings) < room {
		head = append(head, "")
		room--
	}
	from, all := 0, len(settings)
	if all > room {
		from = min(max(m.reviewSel-room/2, 0), all-room)
		settings = settings[from : from+room]
		head[len(head)-1] = sBold.Render("Check everything.") + " " + sSub.Render(fmt.Sprintf("Nothing has been written yet. %d of %d lines; ↑↓ for the rest.", room, all))
	}
	out := head
	for i, l := range settings {
		on := m.reviewFocus == 0 && from+i == m.reviewSel
		value := sText.Render(truncate(l.value, w-14))
		if on {
			value = sText.Render(truncate(l.value, w-32)) + "   " + sDim.Render("enter to change")
		}
		out = append(out, mark(on)+sSub.Render(padRight(l.label, 10))+value)
	}
	return append(out, erase...), hint("↑↓", "pick a line", "enter", "change it / install", "tab", "switch", "esc", "back")
}

// onDisk says what's on the disk now, all of which the install erases
func onDisk(d disk) string {
	if len(d.Partitions) == 0 {
		return "no partitions"
	}
	var parts []string
	for _, p := range d.Partitions {
		s := humanSize(p.Size)
		if p.Label != "" {
			s = p.Label + " " + s
		}
		if p.FSType != "" {
			s += " " + p.FSType
		}
		parts = append(parts, s)
	}
	n := "1 partition"
	if len(parts) > 1 {
		n = fmt.Sprintf("%d partitions", len(parts))
	}
	return n + ", all erased: " + strings.Join(parts, ", ")
}
