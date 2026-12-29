package main

import (
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type optRow int

const (
	optExtras optRow = iota
	optOpenSnitch
	optAgent
	optVault
	optSocket
	optDNS
	optControlDID
	optCustomDNS
	optFingerprint
	optSecureBoot
)

func (m model) optRows() []optRow {
	rows := []optRow{optExtras}
	// it asks its questions on the desktop, so it's only on with one
	if m.a.Desktop != "none" {
		rows = append(rows, optOpenSnitch)
	}
	// without one there's no app to unlock an agent with; one of your own is for settings.json
	if m.a.Desktop != "none" {
		rows = append(rows, optAgent)
		switch m.a.SSHAgent {
		case "proton-pass":
			rows = append(rows, optVault)
		case "custom":
			rows = append(rows, optSocket)
		}
	}
	rows = append(rows, optDNS)
	if m.a.DNS == "controld" {
		rows = append(rows, optControlDID)
	}
	if m.a.DNS == "custom" {
		rows = append(rows, optCustomDNS)
	}
	if m.hasReader {
		rows = append(rows, optFingerprint)
	}
	return append(rows, optSecureBoot)
}

// which of the choices a value is
func choiceOf(choices []choice, value string) int {
	for i, c := range choices {
		if c.value == value {
			return i
		}
	}
	return 0
}

// the value by places on from this one, round the ends
func stepChoice(choices []choice, value string, by int) string {
	n := len(choices)
	return choices[(choiceOf(choices, value)+by+n)%n].value
}

func (a answers) dnsChoice() int { return choiceOf(dnsChoices(), a.DNS) }

// a row with a field to type in, which belongs to the row above it
func (r optRow) isField() bool {
	return r == optVault || r == optSocket || r == optControlDID || r == optCustomDNS
}

func (m model) optRow() optRow {
	rows := m.optRows()
	return rows[min(m.optFocus, len(rows)-1)]
}

func (m *model) focusOpt(r optRow) tea.Cmd {
	for i, x := range m.optRows() {
		if x == r {
			m.optFocus = i
		}
	}
	m.vaultIn.Blur()
	m.socketIn.Blur()
	m.controldIn.Blur()
	m.customDNSIn.Blur()
	switch r {
	case optVault:
		return m.vaultIn.Focus()
	case optSocket:
		return m.socketIn.Focus()
	case optControlDID:
		return m.controldIn.Focus()
	case optCustomDNS:
		return m.customDNSIn.Focus()
	}
	return nil
}

func (m model) optErrs() (vault, socket, controld, custom error) {
	// only what's asked: a change of desktop can leave one that isn't
	if rows := m.optRows(); slices.Contains(rows, optVault) {
		vault = checkVault(strings.TrimSpace(m.vaultIn.Value()))
	} else if slices.Contains(rows, optSocket) {
		s := strings.TrimSpace(m.socketIn.Value())
		if socket = checkSocket(s); s == "" {
			socket = errors.New("a path starting with / or ~/")
		}
	}
	if m.a.DNS == "controld" {
		controld = checkControlD(strings.TrimSpace(m.controldIn.Value()))
	}
	if m.a.DNS == "custom" {
		custom = checkCustomDNS(m.customDNSIn.Value())
	}
	return vault, socket, controld, custom
}

// whether a choice still lacks what it needs, as after going back out of the options with esc
func (a answers) optionsUnanswered() bool {
	return a.Profile == "full" && (a.DNS == "controld" && a.ControlDID == "" ||
		a.DNS == "custom" && len(a.CustomDNS) == 0 ||
		a.Desktop != "none" && a.SSHAgent == "custom" && a.AgentSocket == "")
}

func (m model) keyOptions(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	rows := m.optRows()
	m.optFocus = min(m.optFocus, len(rows)-1)
	row := rows[m.optFocus]
	switch k.String() {
	case "up", "shift+tab":
		if m.optFocus > 0 {
			return m, m.focusOpt(rows[m.optFocus-1])
		}
		return m, nil
	case "down", "tab":
		if m.optFocus < len(rows)-1 {
			return m, m.focusOpt(rows[m.optFocus+1])
		}
		return m, nil
	case "enter":
		ve, se, ce, de := m.optErrs()
		switch {
		case ve != nil:
			m.note = "Vault name: " + ve.Error()
			return m, m.focusOpt(optVault)
		case se != nil:
			m.note = "The agent's socket: " + se.Error()
			return m, m.focusOpt(optSocket)
		case ce != nil:
			m.note = "Resolver id: " + ce.Error()
			return m, m.focusOpt(optControlDID)
		case de != nil:
			m.note = "DNS servers: " + de.Error()
			return m, m.focusOpt(optCustomDNS)
		}
		switch m.a.SSHAgent {
		case "proton-pass":
			m.a.Vault = strings.TrimSpace(m.vaultIn.Value())
		case "custom":
			m.a.AgentSocket = strings.TrimSpace(m.socketIn.Value())
		}
		if m.a.DNS == "controld" {
			m.a.ControlDID = strings.TrimSpace(m.controldIn.Value())
		}
		if m.a.DNS == "custom" {
			m.a.CustomDNS = strings.Fields(m.customDNSIn.Value())
		}
		return m, m.next()
	}
	var cmd tea.Cmd
	switch row {
	case optVault:
		m.vaultIn, cmd = m.vaultIn.Update(k)
		return m, cmd
	case optSocket:
		m.socketIn, cmd = m.socketIn.Update(k)
		return m, cmd
	case optControlDID:
		m.controldIn, cmd = m.controldIn.Update(k)
		return m, cmd
	case optCustomDNS:
		m.customDNSIn, cmd = m.customDNSIn.Update(k)
		return m, cmd
	}
	if row == optDNS || row == optAgent {
		by := 0
		switch k.String() {
		case "x", "space", "right", "l":
			by = 1
		case "left", "h":
			by = -1
		}
		if row == optDNS {
			m.a.DNS = stepChoice(dnsChoices(), m.a.DNS, by)
		} else {
			m.a.SSHAgent = stepChoice(agentChoices(), m.a.SSHAgent, by)
		}
		return m, nil
	}
	if s := k.String(); s != "x" && s != "space" {
		return m, nil
	}
	switch row {
	case optExtras:
		m.a.Extras = !m.a.Extras
	case optOpenSnitch:
		m.a.OpenSnitch = !m.a.OpenSnitch
	case optFingerprint:
		m.a.Fingerprint = !m.a.Fingerprint
	case optSecureBoot:
		m.a.SecureBoot = !m.a.SecureBoot
	}
	return m, nil
}

func (m model) viewOptions(w int) ([]string, string) {
	out := m.header(w)
	out = append(out, sBold.Render("What else should the full install have?")+" "+sSub.Render("All of these can be changed later."), "")
	check := func(on bool) string {
		if on {
			return sGreen.Render(g.checked) + " "
		}
		return sDim.Render(g.unchecked) + " "
	}
	ve, se, ce, de := m.optErrs()
	rows := m.optRows()
	for i, r := range rows {
		focused := i == m.optFocus
		var head, desc string
		var err error
		indent := 4
		switch r {
		case optExtras:
			head, desc = check(m.a.Extras)+sText.Render("Extras"), "shell tools: atuin, fzf, bat, fastfetch, comma and more"
		case optOpenSnitch:
			head, desc = check(m.a.OpenSnitch)+sText.Render("OpenSnitch"), "asks before a program connects to the internet"
		case optAgent:
			c := agentChoices()[choiceOf(agentChoices(), m.a.SSHAgent)]
			head, desc = sText.Render(padRight("SSH agent", 13))+sAccent.Render("< ")+sText.Render(c.label)+sAccent.Render(" >"), c.desc
		case optVault:
			indent = 8
			head, desc = sText.Render(padRight("Vault name", 13))+m.vaultIn.View(), "the Proton Pass vault that holds your SSH keys"
			if m.vaultIn.Value() != "" {
				err = ve
			}
		case optSocket:
			indent = 8
			head, desc = sText.Render(padRight("Socket", 13))+m.socketIn.View(), "the agent's socket, a path starting with / or ~/"
			if m.socketIn.Value() != "" {
				err = se
			}
		case optDNS:
			c := dnsChoices()[m.a.dnsChoice()]
			head, desc = sText.Render(padRight("DNS", 13))+sAccent.Render("< ")+sText.Render(c.label)+sAccent.Render(" >"), c.desc
		case optControlDID:
			indent = 8
			head, desc = sText.Render(padRight("Resolver id", 13))+m.controldIn.View(), "the part before .dns.controld.com in your endpoint's DNS-over-TLS address"
			if m.controldIn.Value() != "" {
				err = ce
			}
		case optCustomDNS:
			indent = 8
			head, desc = sText.Render(padRight("Servers", 13))+m.customDNSIn.View(), "address#name, separated by spaces; the name is the one on the server's certificate"
			if m.customDNSIn.Value() != "" {
				err = de
			}
		case optFingerprint:
			head, desc = check(m.a.Fingerprint)+sText.Render("Fingerprint"), "log in and use sudo with "+m.reader
		case optSecureBoot:
			desc = "own keys; the firmware isn't in Setup Mode, so they go in later"
			if m.setupMode {
				desc = "own keys, put in the firmware now; turn it on there after installing"
			}
			head = check(m.a.SecureBoot) + sText.Render("Secure Boot")
		}
		if focused && r.isField() {
			desc = "type " + desc
		}
		cursor := spaces(indent)
		if focused {
			cursor = spaces(indent-3) + sAccent.Render(g.cursor+"  ")
		}
		out = append(out, cursor+head, spaces(indent+4)+sSub.Render(truncate(desc, w-indent-4)))
		if err != nil {
			out = append(out, spaces(indent+4)+sRed.Render(g.failed+" "+err.Error()))
		}
		// a field stays next to what it belongs to
		if i+1 < len(rows) && rows[i+1].isField() {
			continue
		}
		out = append(out, m.gap()...)
	}
	if m.laptop {
		battery := "    " + sGreen.Render(g.dot) + " " + sText.Render("a battery: laptop extras, thermald and battery reporting")
		if m.roomy() {
			out = append(out, sSub.Render("Found on this machine"), battery)
		} else {
			// the heading would push it off a 24-row screen once the vault field is open
			out = append(out, "    "+sGreen.Render(g.dot)+" "+sText.Render("found a battery: laptop extras, thermald and battery reporting"))
		}
	}
	switch row := m.optRow(); {
	case row.isField():
		return out, hint("type", "to fill it in", "↑↓", "move", "enter", "next step", "esc", "back")
	case row == optDNS || row == optAgent:
		return out, hint("←→", "change", "↑↓", "move", "enter", "next step", "esc", "back")
	}
	return out, hint("x", "tick", "↑↓", "move", "enter", "next step", "esc", "back")
}
