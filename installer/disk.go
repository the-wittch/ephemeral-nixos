package main

import (
	"errors"
	"reflect"
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (m *model) placeDiskCursor() {
	cur := m.listCursor[stDisk]
	for i, d := range m.disks {
		if d.Path == m.a.Disk {
			cur = i
		}
	}
	if cur < 0 || cur >= len(m.disks) || !m.diskUsable(m.disks[cur]) {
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

func (m model) keyDisk(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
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
		now, err := m.observe(m.disks[cur].Path)
		if err == nil && !reflect.DeepEqual(now, m.disks[cur]) {
			err = errors.New(now.Path + " isn't what this list showed any more, so choose again.")
		}
		if err != nil {
			m.scanDisks()
			m.note = err.Error()
			return m, nil
		}
		m.target, m.a.Disk, m.a.DiskID = now, now.Path, now.ID
		return m, m.next()
	}
	m.listCursor[stDisk] = cur
	return m, nil
}

// Lists the disks, each with the identity it had when it was listed.
func (m *model) scanDisks() {
	m.disks, m.diskErr = listDisks()
	for i, d := range m.disks {
		if m.cfg.dryRun || !m.diskUsable(d) {
			continue
		}
		id, err := diskIdentity(m.cfg.scriptsDir, d.Path)
		if err != nil {
			uiLog.Printf("reading the identity of %s: %v", d.Path, err)
		}
		m.disks[i].ID = id
	}
	m.placeDiskCursor()
}

// The disk under a name now: what's on it, whether it can be used, and the identity that
// install.sh compares with right before erasing. What's picked on the list and what's confirmed on
// the review have to equal what this finds, so the disk erased is the one that was on the screen.
func (m model) observe(path string) (disk, error) {
	disks, err := listDisks()
	if err != nil {
		return disk{}, errors.New("Couldn't list the disks: " + err.Error())
	}
	i := slices.IndexFunc(disks, func(d disk) bool { return d.Path == path })
	if i < 0 {
		return disk{}, errors.New(path + " isn't there any more, so choose again.")
	}
	d := disks[i]
	if !m.diskUsable(d) {
		return disk{}, errors.New(path + " can't be used any more; the list says why.")
	}
	if !m.cfg.dryRun {
		if d.ID, err = diskIdentity(m.cfg.scriptsDir, path); err != nil || d.ID == "" {
			return disk{}, errors.New("Couldn't read " + path + ", so choose again.")
		}
	}
	return d, nil
}

// Back to the list when the disk isn't the one that was picked; the name has to be typed again.
func (m model) chooseAgain(why string) (tea.Model, tea.Cmd) {
	m.editing = true
	cmd := m.goTo(stDisk)
	m.note = why
	return m, cmd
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
	// room for what's on the one under the cursor, which is what tells two disks apart
	from, shown := 0, max(m.bodyRows()-len(out)-10, 3)
	if len(m.disks) > shown {
		from = min(max(cur-shown/2, 0), len(m.disks)-shown)
	}
	for i, d := range m.disks {
		if i < from || i >= from+shown {
			continue
		}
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
	if more := len(m.disks) - shown; more > 0 {
		out = append(out, sYellow.Render("   and "+itoa(more)+" more disks, with ↑↓"))
	}
	if cur < 0 {
		out = append(out, "", sYellow.Render(g.warn+" No disk can be used, for the reasons above."),
			sText.Render("  If the one to install on is in use, open a shell from the welcome screen and close what's"),
			sText.Render("  open on it: sudo swapoff -a; sudo umount -R /mnt; sudo cryptsetup close <name>."),
			sText.Render("  More at github.com/the-wittch/ephemeral-nixos, in docs/troubleshooting.md."))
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
	out = append(out, "", sSub.Render("On "+d.Path+" now")+sDim.Render(serial(d)))
	if len(d.Partitions) == 0 {
		out = append(out, sDim.Render("   no partitions"))
	}
	// two lines are kept for the last one
	parts, room := d.Partitions, max(m.bodyRows()-len(out)-2, 2)
	if len(parts) > room {
		parts = parts[:room-1]
	}
	for _, p := range parts {
		line := "   " + padRight(p.Name, 14) + padRight(humanSize(p.Size), 9) + padRight(p.FSType, 13) + p.Label
		out = append(out, sText.Render(truncate(line, w-10))+"  "+sYellow.Render(g.warn+" erased"))
	}
	if more := len(d.Partitions) - len(parts); more > 0 {
		out = append(out, sYellow.Render("   and "+itoa(more)+" more, "+g.warn+" erased too"))
	}
	out = append(out, "", sSub.Render("Dual boot isn't supported. Back up anything you want to keep first."))
	return out, hint("enter", "choose", "↑↓", "move", "esc", "back")
}
