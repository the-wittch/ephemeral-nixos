# Unattended installs

Every question can be answered ahead of time, so only the LUKS passphrase is typed in:

| variable | answer |
|----------|--------|
| `DISK` | the whole disk, e.g. `/dev/nvme0n1` or a `/dev/disk/by-id/` name |
| `INSTALL_HOSTNAME`, `INSTALL_USERNAME` | names |
| `INSTALL_DESKTOP` | `plasma`, `gnome`, `niri`, `umbriel`, or `none` for a server without a desktop |
| `NVIDIA_DRIVER` | `none`, `open` or `legacy` |
| `KEYBOARD_LAYOUT`, `KEYBOARD_VARIANT`, `LOCALE` | e.g. `de`, `nodeadkeys`, `de_DE.UTF-8` |
| `PROFILE` | `full` or `minimal` (the small install) |
| `EXTRAS`, `OPENSNITCH`, `FINGERPRINT`, `SECURE_BOOT` | `true` or `false` |
| `SERVER` | `true` for a server: SSH with keys only, no sleep, and the disk unlocked over SSH after a reboot. On by itself with `INSTALL_DESKTOP=none` |
| `SSH_KEYS` | the public keys that may log into a server, one per line, e.g. `ssh-ed25519 AAAA… you@laptop` |
| `SSH_AGENT` | `desktop` (the desktop's own, the default), `proton-pass`, `bitwarden`, `1password`, or `custom`, which uses `SSH_AGENT_SOCKET`. Bitwarden and 1Password need a desktop. `PASS_SSH_AGENT=true`, from before 3.25.0, still picks `proton-pass` |
| `SSH_AGENT_SOCKET` | the socket of your own SSH agent for `custom`, starting with `/` or `~/` |
| `PASS_SSH_VAULT` | the Proton Pass vault with your SSH keys, for `proton-pass`; no quotes, `$`, backticks or backslashes |
| `ENCRYPTED_DNS` | `none` (the network's DNS, the default), `cloudflare`, `quad9` or `adguard`: DNS over TLS to that provider. `controld` uses `CONTROLD_RESOLVER`, `custom` uses `CUSTOM_DNS` |
| `CUSTOM_DNS` | your own DNS over TLS servers for `custom`, as `address#name` separated by spaces, e.g. `194.242.2.2#dns.mullvad.net` |
| `CONTROLD_RESOLVER` | your Control D resolver id; empty for none. It picks Control D by itself, so `ENCRYPTED_DNS` can stay unset; it can't be set together with another one |
| `APPS` | apps from the `ephemeral apps` catalog, e.g. `obsidian,glow`, on top of the ones ticked by default; `-name` leaves out a default, e.g. `-vlc` |
| `SWAP_SIZE`, `TIMEZONE` | e.g. `16G`, `Europe/Berlin` |
| `PASSWORD_HASH` | the login password as a hash, from `mkpasswd -m yescrypt` |
| `HARDWARE_CONFIG` | a `hardware-configuration.nix` to use instead of detecting one |
| `CONFIRM` | `YES` skips the question that has you type the disk's name before it's erased |
| `ALLOW_DISK_IN_USE` | `1` allows a disk that's in use: mounted, swap, or an open LUKS, LVM or RAID device; normally refused |
| `ALLOW_INSTALLER_IMAGE` | `1` allows a disk that holds an installer image, such as a USB stick; normally refused |
| `ALLOW_STORAGE_MEMBER` | `1` allows a disk that's part of an LVM volume group, ZFS pool, RAID array or btrfs filesystem on several disks, which erases or breaks that storage on its other disks too; normally refused |
| `FORCE_DISK` | `1` is all three of the above at once, as before 3.21.0. It still works, with a warning; set only the one you need |

Another disk with partitions from an earlier Ephemeral Nix install has to be detached first. They have the labels the installer formats by, so it could be the one that's erased, and no variable allows that.

Pass them with `sudo env`, as in the README's install commands. Plain `sudo VAR=...` usually drops them.

## From the ISO

`ephemeral-install --answers answers.json` installs from a file, without the screens:

```json
{
  "diskDevice": "/dev/nvme0n1",
  "confirmDisk": "nvme0n1",
  "desktop": "gnome",
  "hostname": "my-laptop",
  "username": "alice",
  "timeZone": "Europe/Berlin",
  "passphrase": "the LUKS passphrase",
  "password": "the login password",
  "apps": ["obsidian"]
}
```

It takes these keys of [`settings.json`](settings.md): `diskDevice`, `desktop`, `nvidia`, `keyboardLayout`, `keyboardVariant`, `locale`, `timeZone`, `profile`, `extras`, `useOpenSnitch`, `sshAgent`, `sshAgentSocket`, `passSshVault`, `encryptedDns`, `customDns`, `fingerprint`, `secureBoot`, `server`, `sshKeys`, `hostname`, `username` and `swapSize`. Besides them it takes `passphrase`, `password`, `apps`, `controldResolver`, `hardwareConfig` (a path, like `HARDWARE_CONFIG`) and `confirmDisk`, the disk's name as the screens make you type it. A `controldResolver` picks Control D by itself, without `encryptedDns`. `laptop` may be there too, as in a `settings.json`, but the installer sets it itself, from the battery; so may `useControlD`, from before config 7.0.0, which is ignored, and `usePassSshAgent`, from before 7.2.0, where `true` picks `proton-pass`. Any other key stops it before it starts, with the key named: a misspelled one would otherwise leave its setting at the default without a word. The other settings, such as `useTailscale`, go in `settings.json` after the install. Keys left out get the screens' defaults: Umbriel, `us`, `en_US.UTF-8`, `UTC`, the full system with OpenSnitch, not a server, `nixos`, `nixuser` and 4G of swap. A server needs `sshKeys` with at least one key, as a list of whole public keys; `github:` names only work on the screens. The passphrase and the password can each be up to 511 bytes. The file holds both secrets in plain text, so `chmod 600` it and delete it afterwards; the installer warns when others can read it.

The screens and `--answers` ignore `FORCE_DISK`, the `ALLOW_` overrides and `HARDWARE_CONFIG` from the environment they were started in; set them for `install.sh` or `bootstrap.sh` instead.
