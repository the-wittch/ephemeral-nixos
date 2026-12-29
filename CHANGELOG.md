# Changelog

Breaking changes are listed first in each release, with what to do about them. Releases before 3.0.0 aren't listed.

## 3.26.0

### Changed

- New installs get config [v7.4.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The last screen before installing ends with the disk that will be erased, with its model, size and serial number, and fits in 80×24 without cutting anything off.
- The colours read on a light terminal too.

### Fixed

- The larger console font loads on the ISO, and a small screen gets one that fits 80 columns.
- With many disks, the list scrolls. A partition's type and name no longer run together.

## 3.25.2

### Breaking

- `ALLOW_SAME_PARTLABELS` is gone. Partitions are formatted by their labels, so with another disk from an earlier Ephemeral Nix install attached, that disk could be the one written to. Detach it while installing.

### Fixed

- Going back out of the options with esc could leave Control D picked without a resolver id, and the new system without DNS. The review now asks for what's missing before it installs, for your own DNS servers, SSH agent and a server's keys too, and `install.sh` checks it again.
- A passphrase or password longer than 128 characters was cut short without a word. Up to 511 bytes are taken, and a longer one is refused.
- `ephemeral-install --answers` refuses a language or time zone that doesn't exist before the disk is erased.
- `install.sh` run through a link to its folder, as from `/etc/ephemeral-nixos` on the ISO, couldn't read its menus.

### Changed

- New installs get config [v7.3.3](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.25.1

### Changed

- New installs get config [v7.3.2](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.25.0

### Added

- The options ask which SSH agent to use: the desktop's own, Proton Pass, Bitwarden, 1Password, or one you run yourself. For unattended installs that's `SSH_AGENT` and `SSH_AGENT_SOCKET`, or `sshAgent` and `sshAgentSocket` in an `--answers` file. `PASS_SSH_AGENT` and `usePassSshAgent` still work.

### Changed

- New installs get config [v7.2.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.24.0

### Changed

- New installs get config [v7.0.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md). Control D is written to `settings.json` as `"encryptedDns": "controld"`, where that release has it.
- For unattended installs, Control D can be picked with `ENCRYPTED_DNS=controld`, or `"encryptedDns": "controld"` in an `--answers` file, next to the resolver id. The id alone still picks it, and a `useControlD` in the file is still accepted and ignored.
- `install.sh` run by itself has Control D in its DNS menu, and asks for the resolver id only when it's picked.

## 3.23.0

### Changed

- New installs get config [v6.12.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The cursor in the installer's text fields is a mauve block. It used to be dark on dark, and hard to see.

### Fixed

- `ephemeral-install` ends with an error code when its screens can't start, as without a terminal. It used to say what was wrong and end as if it had worked.

## 3.22.1

### Fixed

- A passphrase or password pasted with the end of its line no longer gets a space at the end, which made it a different one from what you copied.

### Changed

- New installs get config [v6.11.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.22.0

### Changed

- The review only accepts the disk that was on the screen when it was picked. If it was swapped, removed, mounted or partitioned since, or can't be read, the installer goes back to the disk list, and the name has to be typed again. "Try again" checks this too.
- The plain prompts ask for the login password twice, and before the disk is erased instead of after.
- Starting the installer again after a failed install and picking Install closes what that attempt left open, so the disk isn't listed as in use.
- The two bootstrap scripts no longer set defaults for the answers; `install.sh` has the same ones.
- The screens hand `install.sh` a finished `settings.json`. The variables for unattended installs and `--answers` work as before.
- An install test run also builds the ISO and boots it, so an ISO that doesn't boot is found before the release is tagged.
- New installs get config [v6.11.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

### Added

- A disk that's part of a btrfs filesystem on several disks is refused, like one from an LVM volume group, ZFS pool or RAID array. `ALLOW_STORAGE_MEMBER=1` lifts it.
- After a failed build, leaving the screens prints a command that goes on without formatting and downloading again.
- The welcome screen says when the date is wrong or the network blocks downloads, instead of "Not connected", and warns under 6 GiB of memory.

### Fixed

- The passphrase screen now types with the same keymap as the prompt at boot. It used another one with the same name, so on some layouts, such as Czech, German and French, a passphrase with certain characters didn't unlock the disk. Where it can't switch, it says so, now also for variants such as Dvorak. Russian, Greek and other layouts without Latin letters are left as they are, since you couldn't type a username; `us,ru` has both.
- Changing the keyboard layout from the review asks for the passphrase and password again.
- The disk that gets erased is the one you picked from the list. If another disk took its name before you confirmed, the installer could go on with that one; now it goes back to the list.
- The small install no longer turns on Secure Boot, encrypted DNS or fingerprint login that was ticked before switching from Full, or that the review doesn't show.
- A swap size without a unit, such as `16`, and a keyboard layout that doesn't exist are refused before the disk is erased instead of after.
- Right before erasing, `install.sh` repeats every check on the disk, not only that it's the same one: evaluating the system takes minutes, in which it can be mounted, or a disk with an earlier install plugged in.
- A disk or partition labels that `lsblk` can't read are refused. Before, they could count as free.
- Going back to the disk list when no disk can be used crashed the installer.
- An app unticked from the review and left with esc was still installed, and a change of desktop there left the old desktop's apps in.
- If only the partition table of an old Ephemeral disk had been removed, the installer could take over the old encrypted system, files included, when the passphrase was the same. It stops now, and trying again formats the disk.
- Every failure says what state the disk is in, and the failed screen shows the error itself instead of that line. It no longer says trying again formats the disk "again" when nothing was formatted.
- An install that was killed shows as failed instead of installing for ever, a second copy of the installer can't disturb a running install, and the last lines of output are always shown.
- README: the commit to compare an ISO's attestation with is in `RELEASE` on `main`, not on the release's tag.

## 3.21.6

### Changed

- New installs get config [v6.10.5](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.5

### Changed

- New installs get config [v6.10.4](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.4

### Changed

- New installs get config [v6.10.3](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.3

### Changed

- New installs get config [v6.10.2](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.2

### Changed

- New installs get config [v6.10.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.1

### Changed

- New installs get config [v6.10.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.21.0

### Changed

- New installs get config [v6.9.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- `FORCE_DISK=1` lifted three unrelated refusals at once. Each now has its own override: `ALLOW_DISK_IN_USE`, `ALLOW_INSTALLER_IMAGE` and `ALLOW_STORAGE_MEMBER`, so an unattended install can allow one without the others. `FORCE_DISK=1` still works as before, with a warning; see [Unattended installs](docs/unattended.md).
- A release tag goes only on a commit the install test passed on, which GitHub now enforces rather than leaving to the release scripts.

## 3.20.1

### Changed

- New installs get config [v6.8.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The passphrase and password screens show a snowflake for each character typed, in a terminal whose font has one. The ISO's text console keeps the dots.

## 3.20.0

### Changed

- New installs get config [v6.8.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The passphrase screen warns, without refusing, when the disk passphrase is shorter than 12 characters or is one a guesser tries first, such as a common word with digits on the end, and suggests a few random words.

## 3.19.0

### Changed

- New installs get config [v6.7.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The screens and the ISO's console take the website's colours, the same ones the installed system now uses, instead of Catppuccin Mocha. They come from the config release the installer pins, and a test fails the build if the screens drift from them.
- The install instructions have a pinned, commit-checked command for installing without the menus, next to the one with them. The `main` route says plainly that no release has tested it.
- The screens and the closing message name the commands as the installed system does, `ephemeral apps`, `ephemeral setup`, `ephemeral doctor`, rather than the older `ephemeral-apps` style names, which still work.

### Fixed

- [Manual install](docs/manual-install.md) checks the disk `settings.json` names and only erases it when the check passes. Before, the check took a disk name of its own and the erase was a separate command, so a refused or mistyped disk didn't stop it.
- The disk screen no longer offers a disk in use, an installer stick or part of LVM, ZFS or RAID when started with `FORCE_DISK=1`. The screens never passed it on, so `install.sh` refused that disk after every question had been answered. `FORCE_DISK=1` still works for `bootstrap.sh` and `install.sh`, as [Unattended installs](docs/unattended.md) says.

## 3.18.3

### Changed

- New installs get config [v6.6.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.18.2

### Changed

- New installs get config [v6.5.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.18.1

### Changed

- New installs get config [v6.5.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.18.0

### Changed

- New installs get config [v6.3.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- Umbriel is the desktop picked unless you choose another, on the screens and with plain prompts. An unattended install without `desktop` gets Umbriel too.

## 3.17.1

### Changed

- New installs get config [v6.2.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.17.0

### Changed

- New installs get config [v6.1.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- New installs are NixOS 26.11, the stable release, rather than unstable.

## 3.16.0

### Changed

- New installs get config [v6.0.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- Handheld is no longer on the Desktop screen, and the controller can't be used to install: the config no longer has the handheld desktop. With it go the on-screen keyboard, the Wi-Fi screen (connect in the live system's own settings first, as before 3.14.0), the button passphrase and writing which handheld it is to `settings.json`.

## 3.15.0

### Added

- Handheld: `settings.json` says which handheld it is, `steamdeck`, `rog-ally`, `legion-go` or `other`, from the names the firmware gives, so the config can add what only that device needs. A Legion Go isn't picked as Handheld by itself, since its controller can't type the passphrase at boot; pick Handheld on the Desktop screen and it's still named.

### Changed

- New installs get config [v5.6.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.14.1

### Fixed

- Handheld: on the passphrase screen the controller no longer starts typing as soon as a passphrase field is picked, which left no way out of the field. Press Y to start typing with the controller and Menu to finish; the rest of the time, B and the d-pad work as on every other screen.
- Handheld: the buttons that type the passphrase are shown as a table in columns, in the normal text colour, rather than one faint line, and the screen says View and Menu, as the Deck and Xbox pads have them, not Select and Start.

### Changed

- New installs get config [v5.5.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.14.0

### Fixed

- Handheld: `install.sh` run on its own, without the screens, asks for the passphrase itself and checks it's made of button characters. Before, disko asked and took anything, so the disk could end up with a passphrase the controller can't type.
- Handheld: the Steam Deck's back buttons are only offered for the passphrase on a Steam Deck. On an Ally they aren't there to press at boot.
- Handheld: OpenSnitch isn't offered, as the config leaves it off where Game Mode can't show its questions.

### Added

- A Steam Deck or an Ally can be installed with its controller: the d-pad and A move through the screens, Y brings up an on-screen keyboard in any text field, and on a handheld's passphrase fields the controller types the passphrase as it will at boot. On a Deck or an Ally the Desktop screen starts on Handheld.
- A Wi-Fi screen in place of nmtui: pick a network and type its password, with the on-screen keyboard if need be. nmtui is still in the shell for hidden networks and work logins.
- Apps the config ticks by default on one desktop only, such as Heroic, Lutris and Decky Loader on a handheld, are ticked when that desktop is picked, and follow a change of desktop until you tick or untick them yourself.

### Changed

- New installs get config [v5.5.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- Handheld: the disk passphrase has to be at least twelve presses, up from eight. Eight presses of fourteen buttons are about 30 bits, which an offline attack on a stolen disk can get through. Disks set up with a shorter one keep working.

## 3.13.0

### Added

- Handheld (beta), on the Desktop screen with config 5.3.0: a Steam Deck or ROG Ally in Steam's Game Mode. Its disk passphrase is pressed on the controller at boot, so the passphrase screen shows what each button types and only takes those characters. The installer itself still needs a keyboard.

### Changed

- New installs get config [v5.3.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.12.1

### Changed

- New installs get config [v5.2.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.12.0

### Changed

- New installs get config [v5.1.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The review screen gives the disk's serial next to its model and size, so two disks of the same model tell apart where you type the name, and a line under it lists the partitions on it now, all of which are erased.
- The screens come up straight away on the Linux console. Before, they waited five seconds for the console to say its background colour, which it never does.

## 3.11.2

### Changed

- New installs get config [v5.0.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.11.1

### Changed

- New installs get config [v4.20.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The screens send the login password's hash to `install.sh` on file descriptor 4, as they send the passphrase on 3, instead of in its environment. `PASSWORD_HASH` still works for `install.sh` and `bootstrap.sh` on their own.
- `bootstrap.sh` and `bootstrap-tui.sh` warn whenever the clone isn't checked against a commit, `main` included. They only warned for other branches and tags before.
- The plain prompts don't ask about OpenSnitch on a machine without a desktop, where it's never turned on. The screens already left it out.
- The weekly release follows the CI run it started on the config PR, rather than the PR's list of checks, and merges only the commit that run tested.

## 3.11.0

### Added

- A search in the app list: `/` opens it, each word you type has to start a word in an app's name or description, Tab ticks a result, and Enter or Esc closes it. On a wide enough screen the results show their category.

### Changed

- New installs get config [v4.18.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The app categories come in the order the config sets, the one `ephemeral-apps` shows too, instead of a list the installer kept itself. Security is now Passwords and Security testing.
- The desktop and install-type menus have shorter lines from the config, so they fit 80 columns; the headless choice is "None".

### Fixed

- Lines that were cut off on an 80×24 screen: the Server screen's description, the battery line on the Options screen once the vault field is open, and the review's line about the disk, which now wraps.
- The review said "NVIDIA, none driver" for a card left on nouveau; it now says so in words. Its apps line starts with how many are picked.

## 3.10.0

### Added

- Servers. A new Server screen asks whether the machine stays on and takes SSH logins with keys only, and for the public keys that may log in: pasted, or `github:yourname` to fetch the ones on your GitHub account.
- "None" on the desktop screen, for a server you only reach over SSH. It ticks Server, leaves OpenSnitch out, and offers only the terminal apps.
- A server's install makes the host key for unlocking its disk over SSH after a reboot, and shows its fingerprint at the end, to check the first time you connect.
- Unattended installs take `SERVER` and `SSH_KEYS`, and `--answers` takes `server` and `sshKeys`.

### Changed

- New installs get config [v4.16.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.12

### Changed

- New installs get config [v4.15.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.11

### Changed

- New installs get config [v4.14.5](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.10

### Changed

- New installs get config [v4.14.4](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.9

### Changed

- New installs get config [v4.14.3](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.8

### Fixed

- The manual install steps work on the NixOS ISO, which doesn't turn on flakes: they take the installer's Nix settings first. They start from a checked clone of a release, run the installer's disk checks on the disk before erasing it, and say plainly that the next step erases it.
- `--answers` refuses a key it doesn't read, and names it, instead of ignoring it. A misspelled `useOpenSnitch` or `secureBoot` used to leave that setting at its default without a word. A setting it doesn't set, such as `useTailscale`, gets an error that says to put it in `settings.json` after the install; `laptop` and `useControlD` are still accepted, since the installer works them out itself. [Unattended installs](docs/unattended.md) lists the keys it reads.
- The troubleshooting entry for a login that fails points to steps that exist.

### Changed

- New installs get config [v4.14.2](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The README lists the installer's questions in the order the screens ask them.

### Added

- CI checks the links between the docs, headings included, with the config's `check-links`.

## 3.9.7

### Fixed

- The check that refuses the disk holding the installer image, and the one that refuses a disk in use, could let either through. Each piped `lsblk` into `grep -q`, which stops at the first match; `lsblk` was then cut off, and that counted as a failure, so a match read as none. A test with long `lsblk` output caught the old checks missing both every time.

### Changed

- New installs get config [v4.11.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.6

### Changed

- New installs get config [v4.11.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The installer keeps no copy of the config's settings rules. The screens and `--answers` check answers with the rules of the config release the installer pins, and `install.sh` checks them through that release's settings before anything touches the disk. A hostname with `_` in the middle is accepted now, as NixOS accepts it.
- `--answers` also refuses an unknown desktop, NVIDIA driver or profile before starting, instead of `install.sh` stopping on it.
- The Nix settings and the fingerprint reader makers are each in one file, `scripts/nix.conf` and `scripts/fingerprint-vendors`, which the screens and the scripts both read.
- The menus for the desktop, NVIDIA driver, install type and DNS come from the config release, in the screens and in the plain prompts. The plain prompts number every menu, DNS included, and take a number, the value or the name.
- The screens find the NVIDIA card and the fingerprint reader, and identify the disk, with the same functions in `scripts/common.sh` that `install.sh` uses, instead of their own copies.
- The welcome screen's snowflake and the ISO's boot splash come from the config release's `welcome-logo` and `wallpaper` packages.

### Added

- `checks.contract`: what the installer still has to repeat from the config, the partition names, the Nix settings in the bootstrap scripts and the settings keys it writes, held against the config release it pins.

## 3.9.5

### Added

- Secure Boot is the last of the options: the machine gets keys of its own, and with the firmware in Setup Mode they go into it during the install. The end of the install says whether they did, and what's left to do in the firmware. Unattended installs take `SECURE_BOOT=true`, or `"secureBoot": true` with `--answers`. The install test does it on firmware in Setup Mode.

### Fixed

- The release after an install test could take the version of an installer release made since its pull request was opened. It stops before merging now.

### Changed

- New installs get config [v4.10.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.4

### Changed

- New installs get config [v4.8.2](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.3

### Fixed

- The username error said it had to start with a letter, but one starting with `_` was always accepted. The message says so now.

### Added

- [Unattended installs](docs/unattended.md) describes the `--answers` file, with an example and its defaults.

### Changed

- New installs get config [v4.8.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.2

### Changed

- New installs get config [v4.7.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.1

### Fixed

- The screens passed `FORCE_DISK`, `ALLOW_SAME_PARTLABELS` and `HARDWARE_CONFIG` on to `install.sh` from the environment they were started in, without showing them, so a disk check could be skipped with nothing on screen. They're ignored there now; unattended installs that run `install.sh` or `bootstrap.sh` directly still use them.
- The passphrase was `install.sh`'s whole standard input, so a question it asked by mistake during a screens install would have taken the passphrase as its answer, and could have printed it in the log. It now arrives on its own file descriptor, which `install.sh` reads and closes before running anything, and only disko gets it.
- Two disks of the same model that report no serial number looked the same to the check made just before erasing. The check now includes where each is plugged in.
- The installer can't leave the passphrase in a core dump: it turns off core dumps for itself when it starts.
- A passphrase or password given in an `--answers` file could contain a newline or other control characters. disko reads the passphrase a line at a time, so the install stopped after the disk had already been erased. Both are refused before anything starts now.

### Added

- `--answers` warns when other users can read the file, since it holds the passphrase and password.
- The README's `gh attestation verify` names the ISO workflow, and says what each check proves.
- The install test checks that neither the passphrase nor the password is in the install logs, on the installed disk or in its store.
- The screens and `install.sh` are tested against the same validation cases, in `installer/testdata/validation.json`, so they can't drift apart on what they accept.

### Changed

- New installs get config [v4.6.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.9.0

### Added

- The app list starts with an everyday set ticked: Firefox, VLC, 7-Zip, Syncthing Tray, htop, ripgrep, dig and the WireGuard tools, plus GNOME Tweaks and Extension Manager on GNOME or Discover and Partition Manager on Plasma. Untick any of them, and they're left out.
- The app list only shows apps for the desktop you picked.
- Unattended installs take `-name` in `APPS` to leave out an app that's ticked by default.

### Changed

- New installs get config [v4.5.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The extras option is now only the shell tools (atuin, fzf, bat, fastfetch, comma and more). Steam, VS Code, Brave and the other apps it used to bring are picked one by one from the app list instead, along with the new Fonts category of Nerd Fonts.

## 3.8.1

### Changed

- New installs get config [v4.4.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.8.0

### Added

- The full install asks where DNS goes: the network's own DNS, as before, or DNS over TLS to Cloudflare, Quad9, AdGuard, Control D, or servers you give under "Other", as `address#name`. It replaces the Control D checkbox; ← and → change it. Unattended installs set it with `ENCRYPTED_DNS` and `CUSTOM_DNS`, and `encryptedDns` and `customDns` in `--answers`. The small install picks it later with `ephemeral-setup`.

### Changed

- New installs get config [v4.3.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.7.7

### Fixed

- Erasing a disk that's part of an LVM volume group or a ZFS pool would have removed the whole group or pool, from its other disks too, even with nothing on it active. Such disks are refused now, RAID members as well, and the disk list marks them. `FORCE_DISK=1` overrides it.
- The ISO was published without ever being booted; only the modules it's built from were tested. Each release's ISO is booted to the installer's welcome screen before it goes out.
- The manual install steps left out the copy in `/persist/etc/nixos-install` that `ephemeral-update --as-installed` needs.

### Changed

- New installs get config [v4.2.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.7.6

### Fixed

- After an install failed past partitioning, a network drop during the download for example, "Try again" stopped at once with "is in use", because the failed attempt had left the disk mounted and unlocked. Choosing another disk failed too, since the old one still held the name `cryptroot`. The installer now records what it opens and closes exactly that before the next attempt, from "Try again", "Change an answer" or "Start over". Anything it didn't open is still refused, as before.
- The install test makes an install fail after partitioning, then checks that the next one on the same disk succeeds.
- The troubleshooting page quoted an old error message, and its fix left LUKS open.
- A disk could be erased under a name that had moved to another disk since you chose it, when a disk was plugged in or out in between. The installer now checks it's still the same disk, by its serial number, size and model, right before erasing, and stops if it isn't.
- The system was only built from your settings after the disk was erased, so a mistake in them cost the old disk for nothing. It's checked first now, before anything is erased.
- The USB stick the installer runs from could be picked when it wasn't mounted, as after booting with `copytoram`. A disk with an installer image on it is refused now whether or not it's mounted.
- A second disk from an earlier Ephemeral Nix install has the same partition names the new system boots by, so the new install could start the old system. The installer refuses while one is attached; `ALLOW_SAME_PARTLABELS=1` overrides it.
- A swap file too big for the disk only failed partway through formatting. It's checked before anything is erased.
- A hardware configuration file kept on a stick mounted at `/mnt` was lost when the disk was mounted there, after the erase. It's copied first.
- Running `ephemeral-install --answers` while an install was going started a second one on the same disk. Only one runs at a time now.
- Trying again replaced the log of the failed attempt. The one before is kept as `/tmp/ephemeral-install.log.1`.
- An install that was killed, or ran out of memory, left the welcome screen with no sign of it. The screen says so now.

### Changed

- The plain prompts ask you to type the disk's name before erasing it, as the screens do, in place of `YES`. `ephemeral-install --answers` needs `"confirmDisk"` naming the disk, for the same reason.
- An error says how far the install got: nothing changed yet, the disk half formatted, or the disk formatted and mounted at `/mnt`.
- Choosing a USB drive shows a warning, so a backup disk isn't erased by mistake.
- CI scans for secrets, lints the workflows with actionlint and zizmor, checks the Go dependencies with `govulncheck`, and tests `common.sh`'s checks and `teardown` against fake disk commands. The install test also checks that a config that doesn't evaluate leaves the disk untouched.
- The workflows ask for their permissions per job.
- The installer's errors say what to type instead, such as "swap is a size like 4G or 8192M, not 4GB", and a disk name that doesn't exist lists the disks there are.
- Before erasing, the installer says what the disk becomes: a 1G boot partition and the rest encrypted, with the swap file inside. At the end it points to `ephemeral-doctor`, `ephemeral-apps`, `ephemeral-update` and `ephemeral-help`.
- The README starts with what to do before installing, and `INSTALL.md`, which repeated it, is gone.

## 3.7.5

### Changed

- New installs get config [v4.0.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The workflows that pin a new config and release the installer keep their GitHub token out of the repository checkout.

## 3.7.4

### Fixed

- Every install since v3.0.0 left `/persist/etc/nixos` readable only by root, so `ephemeral-update` said "no flake at /persist/etc/nixos". The folder is readable by everyone again, like the files in it, and still writable only by root. Config v3.11.0 fixes it on machines that are already installed, when they rebuild.
- The install test checks that the user can read the installed flake.

### Changed

- New installs get config [v3.11.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- `x` ticks options and apps, the same key as in `ephemeral-apps` and `ephemeral-setup`. Space still works.

## 3.7.3

### Changed

- New installs get config [v3.10.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The installer follows the config's new weekly releases: each Tuesday it moves to the newest one, and if the install test passes, a new installer and ISO are released. New installs start with fixes from that week.
- Releases are immutable: once published, a release's tag and files can't change. `gh release verify-asset ephemeral-nix-*.iso -R the-wittch/ephemeral-nixos` checks that an ISO is the one the latest release went out with.
- The Go dependencies get security updates from Dependabot. `golang.org/x/sys` moves to v0.44.0 for GO-2026-5024, which the installer never called.

## 3.7.2

### Fixed

- The app list scrolls. Categories longer than the screen, such as Terminal with 37 apps, were cut off with no way to reach the rest.
- App names and descriptions no longer run together: the name column fits the longest name in the category. The selected app's full description and any warning show under the list, so a shortened row hides nothing.

### Changed

- New installs get config [v3.9.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The installer uses the whole screen, up to 140 columns wide and all of its height. On a 1080p laptop it had left about a third of the width empty.
- When the screen has room, the installer is framed, with the step in the top border. The title decodes out of scrambled characters on the welcome screen, the snowflake flashes mauve and blue as it appears, a light travels along the install's progress bar, and "Installed" glitches in at the end. `e` on the welcome screen turns the animations off, as does `ephemeral-install --no-effects`.

## 3.7.1

### Fixed

- The app list loads on the ISO. It failed every time, because nix wouldn't read the installer's copy of the flake through the link in `/etc`. If it fails for another reason, the screen says why, and `r` tries again.
- The vault name and Control D resolver id fields say what to type, and ticking their option puts the cursor in them.
- The machine and secrets fields show which one has the cursor, say what goes in it, and `enter` goes through them one at a time on both screens.

### Changed

- Problems show in one place, just above the keys, and go away at the next key.
- With no network, the welcome screen starts on Connect to Wi-Fi and moves to Install once it's online.
- Wi-Fi networks joined on the ISO are copied to the new system, root-only like NetworkManager keeps them, so it's online at the first login.
- The snowflake shows on the welcome screen whenever it fits, so on 768 px screens too.
- More space between rows when the screen has room.

## 3.7.0

### Changed

- With a non-US keyboard layout, the console switches to it before the passphrase, so it's typed the way it will be at boot.
- The install runs on its own: leaving the installer, or the installer crashing, doesn't stop it, and running `ephemeral-install` again picks it back up.
- Disks under 32G are marked as tight for a full install.
- The welcome screen shows the installer's version next to the config version it installs.
- `scripts/tui.sh` starts the same installer from a clone of the repo, in place of its own menus. Without a terminal it still falls back to `install.sh`'s prompts.
- The install test goes through the installer's `--answers` mode, so each release checks that the disk unlocks with the passphrase it was given.

## 3.6.0

### Changed

- New installs get config [v3.8.3](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The ISO starts a new installer: one question per screen, `esc` to go back, input checked as you type, and a review screen where any answer can be changed before the disk is touched. Installing needs the disk's name typed, not just a yes. While it installs, it shows the steps instead of raw build output, and if something fails it shows where and offers to try again with the same answers. `install.sh` still does all the disk work, and unattended installs are unchanged.
- The disk passphrase and login password are asked before anything is written, instead of halfway through the install.
- The ISO's console uses Terminus at 24 px and has mauve in its palette, for the installer's colours and the snowflake on its welcome screen.

## 3.5.1

### Fixed

- The disk check asks lsblk whether a device is a whole disk instead of guessing from its name. `/dev/disk/by-id/` names of whole disks are accepted now, and partitions are refused whatever they're called.
- A disk with an open LUKS, LVM or RAID device on it counts as in use, like a mounted one.

### Changed

- New installs get config [v3.8.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.5.0

### Added

- Umbriel as a fourth desktop choice, with the Noctalia shell like niri. It's a young compositor, so its settings and keybinds may still change between releases.

### Changed

- New installs get config [v3.8.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- New installs get config [v3.8.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md): Plasma tiles with Krohnkite and takes its colors from the wallpaper.

## 3.4.2

### Changed

- New installs get config [v3.7.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.4.1

### Changed

- New installs get config [v3.6.2](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.4.0

### Changed

- New installs get config [v3.5.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- The installer refuses a disk with mounted filesystems or swap, such as the USB stick it runs from, and the menu leaves those disks out. `FORCE_DISK=1` overrides it.
- The ISO is named after its release, such as `ephemeral-nix-v3.4.0.iso`.

### Fixed

- The installer took any Proton Pass vault name, including ones with quotes or `$` that the login shell would run as a command. It refuses those now.
- `bootstrap.sh` and `bootstrap-tui.sh` stopped with a permissions error when run from the ISO's copy of the scripts.
- The README didn't say that an install without the menus uses the user `nixuser` and skips the apps.

### Added

- A private way to report security problems, in `SECURITY.md`. The install problem form asks how you installed.
- A hardware page: what's required, what's been tested and what the installer detects. Also CONTRIBUTING.md and a pull request template.
- The installer's output is saved to `/tmp/ephemeral-install.log`, and a successful install keeps a copy in `/var/log/ephemeral-install.log` for bug reports.

## 3.3.0

### Added

- For the full system, the installer offers the same apps as `ephemeral-apps`, so they're there on the first boot. Unattended installs use `APPS`, e.g. `APPS=obsidian,glow`.

### Changed

- New installs get config [v3.4.0](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).

## 3.2.5

### Changed

- The install test now boots the ISO's own live system and installs from its read-only copy of the scripts, so it catches problems that only show up on the ISO.
- CI checks on every pull request that the ISO still has Wi-Fi, NetworkManager and the installer.

### Fixed

- When a release already had a changelog entry, the monthly pin would have added a second heading for the same version.

## 3.2.4

### Changed

- New installs get config [v3.3.1](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md), with the Terminal apps in `ephemeral-apps`.

### Added

- Keyboard layout, variant, language and timezone are picked from a list you can type to narrow down, in place of typing the exact name. Something not in the list can still be typed in, such as `us,de` for two layouts.
- The ISO comes with a build attestation. `gh attestation verify` checks it was built by this repo's CI.
- Monthly releases run on their own: once the install test passes on the `follow config` PR, it's merged and released.

### Fixed

- The README said the installer used config v3.2.3, which doesn't exist. It uses v3.2.1.

## 3.2.3

### Fixed

- The ISO's installer stopped right away with a permissions error. It tried to make `install.sh` executable, but the ISO runs it from the read-only Nix store.
- Installs from the ISO left the files in `/persist/etc/nixos` read-only. They are now copied as normal, editable files.
- After you set up Wi-Fi in `nmtui`, the ISO waits for the connection before it checks again, so the installer starts instead of asking a second time.

## 3.2.2

### Fixed

- Wi-Fi on the ISO: NetworkManager showed every Wi-Fi card as unavailable, because the ISO turned off the wpa_supplicant it needs.

## 3.2.0

### Added

- The Ephemeral Nix ISO: the installer on the minimal NixOS ISO, branded, starting on its own. Each release has it attached.
- A monthly workflow that opens a PR pointing the installer at the newest config release.
- The README is split: the overview stays, the reference moves to `docs/`, one topic per page.

### Changed

- The installer asks what to install and installs it: the full system by default, with OpenSnitch, the Proton Pass SSH agent and Control D as options, or a small install to finish later with `ephemeral-setup`. Unattended installs use `PROFILE`, `OPENSNITCH`, `PASS_SSH_AGENT`, `PASS_SSH_VAULT` and `CONTROLD_RESOLVER`.
- The end-to-end install test installs the full system.

## 3.1.0

### Added

- An end-to-end test that runs `install.sh` in an offline VM, then unlocks and boots the disk it wrote. It runs on demand, not on every pull request.
- Unattended installs: `PASSWORD_HASH` and `HARDWARE_CONFIG` answer the last two questions ahead of time.
- Offline installs: when the system is already built in the live environment, the installer copies it to the disk instead of building it again.

### Changed

- The disk is confirmed once; disko no longer asks a second time.
- Partitioning runs the machine's own disko script instead of `nix run disko`, so an install no longer downloads a second copy of nixpkgs. `flake.nix` drops its `disko` input.

## 3.0.0

### Breaking

- **No modules of its own.** The installer's `flake.nix` is now the machine flake: it installs the `minimal` profile of [ephemeral-nixos-config](https://github.com/the-wittch/ephemeral-nixos-config) v3.0.0 through `lib.mkFlake`. The system it installs is the same as before. Existing machines aren't affected; to move one onto this layout, see the config repo's [CHANGELOG](https://github.com/the-wittch/ephemeral-nixos-config/blob/main/CHANGELOG.md).
- **chezmoi is gone**, with `CHEZMOI_REPO` and `CHEZMOI_REV`.
- **`FLAKE_INPUTS` is gone.** Installs always use the pinned `flake.lock`.

### Added

- A read-only copy of the installed config in `/persist/etc/nixos-install`, to rebuild back to the fresh-install system.
- Opting into the full config is one setting, `"profile": "full"`, instead of switching repos.
- Issue templates.
