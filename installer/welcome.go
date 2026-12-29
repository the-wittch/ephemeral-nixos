package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var welcomeItems = []string{"Install", "Connect to Wi-Fi", "Open a shell"}

func (m model) keyWelcome(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cur := m.listCursor[stWelcome]
	switch k.String() {
	case "left", "up", "shift+tab":
		if cur > 0 {
			cur--
		}
	case "right", "down", "tab":
		if cur < len(welcomeItems)-1 {
			cur++
		}
	case "e":
		m.cfg.effects = !m.cfg.effects
		return m, nil
	case "q":
		m.quitTo = "shell"
		return m, tea.Quit
	case "enter":
		switch cur {
		case 0:
			if m.isOnline == nil || !*m.isOnline {
				_, m.note = offlineReason(m.offline, time.Now())
				return m, nil
			}
			if !m.uefi {
				m.note = "This computer started in legacy BIOS mode. Restart it in UEFI mode to install."
				return m, nil
			}
			// left mounted by an install that ended after its screens were closed, the disk to install
			// on would be listed as in use
			if err := teardown(m.cfg); err != nil {
				m.note = "Couldn't close what the last try left open: " + err.Error()
				return m, nil
			}
			// the list builds the config, so only once an install is under way
			return m, tea.Batch(m.goTo(stDisk), loadCatalogCmd(m.cfg))
		case 1:
			nmtui := exec.Command("nmtui")
			// it needs the terminal, which screenOutput isn't
			nmtui.Stdout = os.Stdout
			return m, tea.ExecProcess(nmtui, func(error) tea.Msg { return execDoneMsg{} })
		case 2:
			m.quitTo = "shell"
			return m, tea.Quit
		}
	}
	m.listCursor[stWelcome] = cur
	return m, nil
}

func (m model) viewWelcome(w int) ([]string, string) {
	var out []string
	out = append(out, strings.Split(renderWord(m.spinFrame, m.age(), m.cfg.effects), "\n")...)
	out = append(out, "", sText.Render("NixOS on an encrypted disk, with a fresh root at every boot."))
	out = append(out, sSub.Render("Your home folder stays, and what the config keeps. The rest of / is wiped."), "")

	var status string
	switch {
	case m.isOnline == nil:
		status = m.spin() + sText.Render(" Checking the internet connection")
	case *m.isOnline:
		status = sGreen.Render(g.dot) + sText.Render(" Online")
	default:
		why, _ := offlineReason(m.offline, time.Now())
		status = sYellow.Render(g.dot) + sText.Render(" "+why)
	}
	var vers []string
	if m.cfg.version != "" {
		vers = append(vers, "installer "+m.cfg.version)
	}
	if m.configVer != "" {
		vers = append(vers, "config "+m.configVer)
	}
	ver := strings.Join(vers, " · ")
	out = append(out, status+spaces(max(w-lipgloss.Width(status)-lipgloss.Width(ver), 2))+sDim.Render(ver))
	facts := []string{}
	if m.uefi {
		facts = append(facts, g.dot+" UEFI")
	} else {
		facts = append(facts, g.warn+" not UEFI")
	}
	if m.memGiB > 0 {
		mem := strconv.Itoa(m.memGiB) + " GiB memory"
		if m.memGiB < minMemoryGiB {
			facts = append(facts, g.warn+" "+mem+"; under "+strconv.Itoa(minMemoryGiB)+" may run out")
		} else {
			facts = append(facts, g.dot+" "+mem)
		}
	}
	out = append(out, sDim.Render(strings.Join(facts, "   ")), "")

	var items []string
	offline := m.isOnline != nil && !*m.isOnline
	for i, it := range welcomeItems {
		switch {
		case i == m.listCursor[stWelcome]:
			items = append(items, sCursor.Render(" "+g.cursor+" "+it+" "))
		case i == 0 && offline:
			items = append(items, " "+sDim.Render(it+" (needs internet)")+" ")
		default:
			items = append(items, " "+sText.Render(it)+" ")
		}
	}
	out = append(out, strings.Join(items, "   "), "")
	if m.cfg.dryRun {
		out = append(out, sYellow.Render("Dry run: nothing is written to any disk."))
	} else {
		out = append(out, sYellow.Render(g.warn)+sText.Render(" Installing erases one whole disk."),
			sSub.Render("  Nothing is written until you type that disk's name on the last screen."))
	}
	if m.logo != nil {
		logo := strings.Split(renderLogo(m.logo, m.spinFrame, m.age(), m.cfg.effects), "\n")
		if len(logo)+1+len(out) <= m.bodyRows() {
			out = append(append(logo, ""), out...)
		}
	}
	effects := "effects off"
	if !m.cfg.effects {
		effects = "effects on"
	}
	return out, hint("enter", "select", "←→", "move", "e", effects, "q", "quit")
}
