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
	danger       bool
}

func (m model) reviewLines() []reviewLine {
	d := m.target
	diskVal := strings.TrimSpace(m.a.Disk + "  " + d.Model + "  " + humanSize(d.Size))
	// the serial tells apart two disks of the same model and size, right where the name is typed
	if d.Serial != "" {
		diskVal += "  serial " + d.Serial
	}
	lines := []reviewLine{{"DISK", diskVal + "  erased", stDisk, true}, {"ON IT", onDisk(d), stDisk, true}}
	lines = append(lines, reviewLine{"DESKTOP", m.labelFor(stDesktop), stDesktop, false})
	if m.hasGPU {
		gfx := "NVIDIA's " + m.a.Nvidia + " driver"
		if m.a.Nvidia == "none" {
			gfx = "NVIDIA card, on the open-source nouveau driver"
		}
		lines = append(lines, reviewLine{"GRAPHICS", gfx, stGraphics, false})
	}
	region := m.a.Layout
	if m.a.Variant != "" {
		region += " (" + m.a.Variant + ")"
	}
	lines = append(lines, reviewLine{"REGION", region + " · " + m.a.Locale + " · " + m.a.Timezone, stRegion, false})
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
		lines = append(lines, reviewLine{"INSTALL", v, stOptions, false})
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
		lines = append(lines, reviewLine{"APPS", apps, stApps, false})
	} else {
		lines = append(lines, reviewLine{"INSTALL", "Small; the rest later with ephemeral setup", stType, false})
	}
	lines = append(lines,
		reviewLine{"MACHINE", m.a.Hostname + " · " + m.a.Username + " · " + m.a.Swap + " swap", stMachine, false},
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
		reviewLine{"SERVER", server, stServer, false},
		reviewLine{"SECRETS", secrets, stSecrets, false},
	)
	return lines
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
		m.reviewFocus = 0
		m.confirmIn.Blur()
		if m.reviewSel > 0 {
			m.reviewSel--
		}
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
	out := m.header(w)
	out = append(out, sBold.Render("Check everything.")+" "+sSub.Render("Nothing has been written yet. Pick a line to change it."), "")
	lines := m.reviewLines()
	// the header, the lines, the confirmation box and the dry-run line
	spaced := m.roomy() && 5+2*len(lines)+5 <= m.bodyRows()
	for i, l := range lines {
		val := truncate(l.value, w-16)
		if l.danger {
			val = sRed.Render(val)
		}
		line := sDim.Render(padRight(l.label, 10)) + val
		if m.reviewFocus == 0 && i == m.reviewSel {
			out = append(out, sSel.Render(" "+g.cursor+" ")+line+"   "+sDim.Render("enter to change"))
		} else {
			out = append(out, "   "+line)
		}
		if spaced {
			out = append(out, "")
		}
	}
	name := filepath.Base(m.a.Disk)
	prompt := "Type " + sRed.Bold(true).Render(name) + " to erase it and install:  "
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(cDim.pick()).Padding(0, 1).Width(w)
	if m.reviewFocus == 1 {
		box = box.BorderForeground(cAccent.pick())
	}
	if !spaced {
		out = append(out, "")
	}
	out = append(out, strings.Split(sSub.Width(w).Render(m.a.Disk+" becomes a 1G boot partition and the rest encrypted, with a "+m.a.Swap+" swap file inside."), "\n")...)
	out = append(out, strings.Split(box.Render(prompt+m.confirmIn.View()), "\n")...)
	if m.cfg.dryRun {
		out = append(out, sYellow.Render("Dry run: install.sh won't run."))
	}
	return out, hint("↑↓", "pick a line", "enter", "change it / install", "tab", "switch", "esc", "back")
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
