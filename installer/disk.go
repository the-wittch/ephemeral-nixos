package main

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) placeDiskCursor() {
	cur := m.listCursor[stDisk]
	for i, d := range m.disks {
		if d.Path == m.a.Disk {
			cur = i
		}
	}
	if cur >= len(m.disks) || (cur < len(m.disks) && !m.diskUsable(m.disks[cur])) {
		cur = -1
		for i, d := range m.disks {
			if m.diskUsable(d) {
				cur = i
				break
			}
		}
	}
	m.listCursor[stDisk] = cur
}

// The screens never offer a disk install.sh would refuse. Its overrides, such as
// ALLOW_DISK_IN_USE, are its alone, and the screens don't pass them on (inheritedEnv), so
// honouring them here would only fail at the very end.
func (m model) diskUsable(d disk) bool {
	return !(d.InUse || d.Installer || d.Member != "")
}

func (m model) keyDisk(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	cur := m.listCursor[stDisk]
	switch k.String() {
	case "up":
		for i := cur - 1; i >= 0; i-- {
			if m.diskUsable(m.disks[i]) {
				cur = i
				break
			}
		}
	case "down":
		for i := cur + 1; i < len(m.disks); i++ {
			if m.diskUsable(m.disks[i]) {
				cur = i
				break
			}
		}
	case "enter":
		if cur < 0 || cur >= len(m.disks) {
			return m, nil
		}
		// what's under this name now has to be what the list shows
		shown := m.disks[cur]
		id, err := m.identify(shown)
		if err != nil {
			m.disks, m.diskErr = listDisks()
			m.placeDiskCursor()
			m.note = err.Error()
			return m, nil
		}
		m.a.Disk, m.a.DiskID = shown.Path, id
		return m, m.next()
	}
	m.listCursor[stDisk] = cur
	return m, nil
}

// The identity install.sh compares with right before erasing, taken when the disk is picked, so
// the disk confirmed on the review is the one on this list, whatever is plugged in or out after.
func (m model) identify(shown disk) (string, error) {
	if m.cfg.dryRun {
		return "", nil
	}
	id, err := diskIdentity(m.cfg.scriptsDir, shown.Path)
	if err != nil {
		return "", errors.New("Couldn't read " + shown.Path + ": " + err.Error())
	}
	now, err := listDisks()
	if err != nil {
		return "", errors.New("Couldn't list the disks: " + err.Error())
	}
	for _, d := range now {
		if d.Path == shown.Path && d.Serial == shown.Serial && d.Model == shown.Model && d.Size == shown.Size {
			return id, nil
		}
	}
	return "", errors.New(shown.Path + " is another disk now, so choose again.")
}

func (m model) viewDisk(w int) ([]string, string) {
	out := m.header(w)
	out = append(out, sBold.Render("Which disk should NixOS go on?")+" "+sSub.Render("Everything on it is erased."), "")
	if m.diskErr != nil {
		out = append(out, sRed.Render(g.failed+" Couldn't list the disks: "+m.diskErr.Error()))
		return out, hint("esc", "back")
	}
	out = append(out, sDim.Render("   "+padRight("DEVICE", 18)+padRight("SIZE", 9)+padRight("TYPE", 7)+"MODEL"))
	cur := m.listCursor[stDisk]
	for i, d := range m.disks {
		line := padRight(d.Path, 18) + padRight(humanSize(d.Size), 9) + padRight(d.Tran, 7) + truncate(d.Model, 30)
		switch {
		case !m.diskUsable(d) && d.Installer:
			out = append(out, sDim.Render("   "+line+"  installer image"))
		case !m.diskUsable(d) && d.InUse:
			out = append(out, sDim.Render("   "+line+"  in use"))
		case !m.diskUsable(d):
			out = append(out, sDim.Render("   "+line+"  "+d.Member+" member"))
		case d.Size < minDiskSize:
			out = append(out, row(i == cur, w-14, line)+sYellow.Render("  "+g.warn+" small"))
		default:
			out = append(out, row(i == cur, w, line))
		}
	}
	if cur < 0 {
		out = append(out, "", sYellow.Render(g.warn+" No disk can be used. Close what's open on the one to install on; the troubleshooting page says how."))
		return out, hint("esc", "back")
	}
	d := m.disks[cur]
	if d.Size < minDiskSize {
		out = append(out, "", sYellow.Render(g.warn+" ")+sText.Render(humanSize(d.Size)+" is tight: a full install with a few apps needs about 32G, and old versions"),
			sText.Render("  of the system stay until they're cleaned up. It works for a small install."))
	}
	if d.Tran == "usb" {
		out = append(out, "", sYellow.Render(g.warn+" ")+sText.Render("This is a USB drive. Make sure it isn't one you meant to keep, such as a backup."))
	}
	out = append(out, "", sSub.Render("On "+d.Path+" now"))
	if len(d.Partitions) == 0 {
		out = append(out, sDim.Render("   no partitions"))
	}
	for _, p := range d.Partitions {
		line := "   " + padRight(p.Name, 14) + padRight(humanSize(p.Size), 9) + padRight(p.FSType, 8) + p.Label
		out = append(out, sText.Render(line)+"  "+sYellow.Render(g.warn+" erased"))
	}
	out = append(out, "", sSub.Render("Dual boot isn't supported. Back up anything you want to keep first."))
	return out, hint("enter", "choose", "↑↓", "move", "esc", "back")
}
