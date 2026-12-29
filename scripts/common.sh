# shellcheck shell=bash

die() {
  echo "error: $*" >&2
  exit 1
}
info() { echo "==> $*"; }

# scripts/nix.conf, which the screens read too; bootstrap.sh and bootstrap-tui.sh keep a copy, since
# they run before there's a clone to read it from
set_nix_config() {
  local conf
  conf=$(<"$SCRIPT_DIR/nix.conf")
  export NIX_CONFIG="${NIX_CONFIG-}
$conf"
}

validate_bool() {
  [[ $2 == true || $2 == false ]] || die "$1 must be true or false (got: $2)"
}

validate_apps() {
  [[ $1 =~ ^[A-Za-z0-9._+\ -]*$ ]] || die "APPS has to be app names separated by commas or spaces (got: $1)"
}

# device names go into prompts; drop escape sequences
printable() {
  tr -cd '[:print:]\n'
}

# vendor 10de, pci class 03 (display); the screens call this too. lspci's name, without the
# revision, and only the model in brackets when it gives one
nvidia_gpu() {
  local d name
  for d in /sys/bus/pci/devices/*; do
    [[ -r $d/vendor && -r $d/class ]] || continue
    if [[ $(<"$d/vendor") == 0x10de && $(<"$d/class") == 0x03* ]]; then
      name=$(lspci -s "${d##*/}" 2>/dev/null | sed -E 's/^[0-9a-f:.]+ [^:]*: //; s/ *\(rev [0-9a-f]+\)$//; s/.*\[([^]]*)\]$/\1/' || true)
      printf '%s\n' "${name:-an NVIDIA card}" | printable
      return 0
    fi
  done
  return 1
}

# asks for the login password twice, since root has none and a typo would lock everyone out;
# sets REPLY
ask_password() {
  local again
  while :; do
    IFS= read -rs -p "Login password for $1: " REPLY || die "no login password given"
    echo >&2
    if [[ -z $REPLY ]]; then
      echo "  it can't be empty" >&2
      continue
    fi
    IFS= read -rs -p "The same again: " again || die "no login password given"
    echo >&2
    [[ $REPLY != "$again" ]] || return 0
    echo "  the two aren't the same; type it again" >&2
  done
}

warn_luks_layout() {
  [[ "$1${2:-}" == us ]] && return 0
  set -- "$1${2:+ ($2)}"
  echo
  echo "  Heads up: you type the LUKS passphrase in a moment with this live system's"
  echo "  keyboard layout, but at boot with '$1'. Switch the live session to '$1' first,"
  echo "  or use a passphrase that types the same on both layouts."
  echo
}

has_battery() {
  local b
  for b in /sys/class/power_supply/BAT*; do
    [[ -e $b ]] && return 0
  done
  return 1
}

# the makers in scripts/fingerprint-vendors; the screens call this too
fingerprint_reader() {
  local d v vendors name
  vendors=$(awk '$1 !~ /^#/ { print $1 }' "$SCRIPT_DIR/fingerprint-vendors")
  for d in /sys/bus/usb/devices/*; do
    [[ -r $d/idVendor ]] || continue
    v=$(<"$d/idVendor")
    if grep -qxF -- "$v" <<<"$vendors"; then
      name=$(printf '%s %s' "$(cat "$d/manufacturer" 2>/dev/null)" "$(cat "$d/product" 2>/dev/null)" | sed 's/^ *//; s/ *$//')
      printf '%s (%s)\n' "${name:-a fingerprint reader}" "$v" | printable
      return 0
    fi
  done
  return 1
}

# Reads what install.sh needs itself out of a settings file; the rest it only passes on.
read_settings() {
  local out
  local -a got
  # shellcheck disable=SC2016 # the ${...} are Nix's
  out=$(S_FILE=$1 nix eval --impure --raw --expr '
    let
      settings = builtins.fromJSON (builtins.readFile (builtins.getEnv "S_FILE"));
      show = v: if builtins.isString v then v else builtins.toJSON v;
    in
    builtins.concatStringsSep "\n" (map (k: show (settings.${k} or false)) [
      "diskDevice" "username" "swapSize" "keyboardLayout" "keyboardVariant" "secureBoot" "server"
    ])
  ') || die "can't read the settings in $1"
  mapfile -t got <<<"$out"
  ((${#got[@]} == 7)) || die "a setting in $1 has a newline in it"
  # shellcheck disable=SC2034 # install.sh's
  {
    DISK=${got[0]} INSTALL_USERNAME=${got[1]} SWAP_SIZE=${got[2]}
    KEYBOARD_LAYOUT=${got[3]} KEYBOARD_VARIANT=${got[4]} SECURE_BOOT=${got[5]} SERVER=${got[6]}
  }
}

# PASS_SSH_AGENT is from before config 7.2.0; an SSH_AGENT next to it is newer
old_ssh_agent() {
  [[ -n ${PASS_SSH_AGENT:-} ]] || return 0
  validate_bool PASS_SSH_AGENT "$PASS_SSH_AGENT"
  [[ $PASS_SSH_AGENT != true ]] || SSH_AGENT=${SSH_AGENT:-proton-pass}
}

# The answers given as variables: defaults for what wasn't asked, and nothing that the rest of
# them rules out.
settle_answers() {
  INSTALL_HOSTNAME=${INSTALL_HOSTNAME:-nixos}
  INSTALL_USERNAME=${INSTALL_USERNAME:-nixuser}
  SWAP_SIZE=${SWAP_SIZE:-4G}
  TIMEZONE=${TIMEZONE:-UTC}
  EXTRAS=${EXTRAS:-false}
  OPENSNITCH=${OPENSNITCH:-true}
  old_ssh_agent
  SSH_AGENT=${SSH_AGENT:-desktop}
  SSH_AGENT_SOCKET=${SSH_AGENT_SOCKET:-}
  PASS_SSH_VAULT=${PASS_SSH_VAULT:-Personal}
  CONTROLD_RESOLVER=${CONTROLD_RESOLVER:-}
  ENCRYPTED_DNS=${ENCRYPTED_DNS:-none}
  CUSTOM_DNS=${CUSTOM_DNS:-}
  local b
  for b in EXTRAS OPENSNITCH FINGERPRINT SECURE_BOOT SERVER; do
    validate_bool "$b" "${!b}"
  done
  [[ $ENCRYPTED_DNS == custom ]] || CUSTOM_DNS=
  [[ $SERVER == true ]] || SSH_KEYS=
  if [[ $PROFILE == minimal ]]; then
    EXTRAS=false
    SSH_AGENT=desktop
    CONTROLD_RESOLVER=
    [[ $ENCRYPTED_DNS != controld ]] || ENCRYPTED_DNS=none
    # shellcheck disable=SC2034 # install.sh's
    APPS=
  fi
  if [[ -n $CONTROLD_RESOLVER ]]; then
    # the id alone is enough to pick Control D
    [[ $ENCRYPTED_DNS != none ]] || ENCRYPTED_DNS=controld
    [[ $ENCRYPTED_DNS == controld ]] ||
      die "pick one of Control D and ENCRYPTED_DNS=$ENCRYPTED_DNS; DNS can only go to one of them"
  elif [[ $ENCRYPTED_DNS == controld ]]; then
    die "Control D needs your resolver id, in CONTROLD_RESOLVER"
  fi
  case $SSH_AGENT in
    desktop | proton-pass | custom) ;;
    # they're apps on it
    bitwarden | 1password) [[ $INSTALL_DESKTOP != none ]] || SSH_AGENT=desktop ;;
    *) die "SSH_AGENT must be desktop, proton-pass, bitwarden, 1password or custom, not '$SSH_AGENT'" ;;
  esac
  [[ $SSH_AGENT != custom || -n $SSH_AGENT_SOCKET ]] ||
    die "SSH_AGENT=custom needs the agent's socket, in SSH_AGENT_SOCKET"
  LAPTOP=false
  if has_battery; then
    LAPTOP=true
  fi
}

# settings.json from the answers given as variables. installer/install.go writes the same file for
# the screens, and its tests compare the two.
write_settings() {
  # values go in through the environment, so nothing needs escaping
  # shellcheck disable=SC2016 # the ${...} below is nix interpolation
  S_HOSTNAME=$INSTALL_HOSTNAME S_USERNAME=$INSTALL_USERNAME S_DISK=$DISK \
    S_SWAP=$SWAP_SIZE S_TZ=$TIMEZONE S_DESKTOP=$INSTALL_DESKTOP S_NVIDIA=$NVIDIA_DRIVER \
    S_KB=$KEYBOARD_LAYOUT S_KBV=$KEYBOARD_VARIANT S_LOCALE=$LOCALE S_LAPTOP=$LAPTOP S_FP=$FINGERPRINT S_EXTRAS=$EXTRAS \
    S_PROFILE=$PROFILE S_OPENSNITCH=$OPENSNITCH S_AGENT=$SSH_AGENT S_SOCKET=$SSH_AGENT_SOCKET S_VAULT=$PASS_SSH_VAULT S_DNS=$ENCRYPTED_DNS S_CUSTOMDNS=$CUSTOM_DNS \
    S_SB=$SECURE_BOOT S_SERVER=$SERVER S_SSHKEYS=$SSH_KEYS \
    nix eval --impure --raw --expr '
      let
        e = builtins.getEnv;
        fields = [
          [ "hostname" (e "S_HOSTNAME") ]
          [ "username" (e "S_USERNAME") ]
          [ "diskDevice" (e "S_DISK") ]
          [ "swapSize" (e "S_SWAP") ]
          [ "timeZone" (e "S_TZ") ]
          [ "desktop" (e "S_DESKTOP") ]
          [ "profile" (e "S_PROFILE") ]
          [ "nvidia" (e "S_NVIDIA") ]
          [ "keyboardLayout" (e "S_KB") ]
          [ "keyboardVariant" (e "S_KBV") ]
          [ "locale" (e "S_LOCALE") ]
          [ "extras" (e "S_EXTRAS" == "true") ]
          [ "laptop" (e "S_LAPTOP" == "true") ]
          [ "fingerprint" (e "S_FP" == "true") ]
          [ "useOpenSnitch" (e "S_OPENSNITCH" == "true") ]
        ]
        ++ (if e "S_AGENT" != "desktop" then [ [ "sshAgent" (e "S_AGENT") ] ] else [ ])
        ++ (if e "S_AGENT" == "custom" then [ [ "sshAgentSocket" (e "S_SOCKET") ] ] else [ ])
        ++ (if e "S_AGENT" == "proton-pass" then [ [ "passSshVault" (e "S_VAULT") ] ] else [ ])
        # only written when set, so the installer also works with a config release from before it
        ++ (if e "S_DNS" != "none" then [ [ "encryptedDns" (e "S_DNS") ] ] else [ ])
        ++ (
          if e "S_DNS" == "custom" then
            [ [ "customDns" (builtins.filter (s: builtins.isString s && s != "") (builtins.split " +" (e "S_CUSTOMDNS"))) ] ]
          else
            [ ]
        )
        ++ (if e "S_SB" == "true" then [ [ "secureBoot" true ] ] else [ ])
        ++ (
          if e "S_SERVER" == "true" then
            [
              [ "server" true ]
              [ "sshKeys" (builtins.filter (k: builtins.isString k && k != "") (builtins.split "\n" (e "S_SSHKEYS"))) ]
            ]
          else
            [ ]
        );
        line = f: "  ${builtins.toJSON (builtins.elemAt f 0)}: ${builtins.toJSON (builtins.elemAt f 1)}";
      in
      "{\n" + builtins.concatStringsSep ",\n" (map line fields) + "\n}\n"
    '
}

is_block() { [[ -b $1 ]]; }

validate_disk() {
  local d=$1 type
  is_block "$d" || die "$d isn't a disk on this machine. The disks are:
$(lsblk -dpn -o NAME,SIZE,MODEL -e 7,11 2>/dev/null | grep -v '^/dev/zram' | sed 's/^/  /')"
  type=$(lsblk -ndo TYPE "$d" 2>/dev/null) || die "lsblk can't read $d"
  case $type in
    disk | loop) ;;
    part) die "$d is a partition; use the whole disk, e.g. /dev/nvme0n1" ;;
    *) die "$d is a $type device, not a whole disk" ;;
  esac
  if [[ ${FORCE_DISK:-} == 1 ]]; then
    echo "warning: FORCE_DISK=1 lifts all three disk refusals; it still works, but set only the one you need: ALLOW_DISK_IN_USE, ALLOW_INSTALLER_IMAGE or ALLOW_STORAGE_MEMBER" >&2
  fi
  # booted with copytoram, the stick isn't mounted any more
  if holds_installer_image "$d" && ! allowed ALLOW_INSTALLER_IMAGE; then
    die "$d holds an installer image, likely the USB stick this runs from. Pick another disk, or set ALLOW_INSTALLER_IMAGE=1"
  fi
  if disk_in_use "$d" && ! allowed ALLOW_DISK_IN_USE; then
    die "$d is in use (mounted, swap, or an open LUKS, LVM or RAID device), so it may be the disk you booted from. If it's the right disk, close what's open on it: sudo swapoff -a; sudo umount -R /mnt; sudo cryptsetup close <name>. Or set ALLOW_DISK_IN_USE=1"
  fi
  local group
  group=$(storage_member "$d") || (($? == 1)) || die "lsblk can't read $d"
  if [[ -n $group ]] && ! allowed ALLOW_STORAGE_MEMBER; then
    die "$d is part of $group. Erasing it removes or breaks all of that, on its other disks too, not only on $d. Pick another disk, or set ALLOW_STORAGE_MEMBER=1 if that's what you want"
  fi
}

# one refusal lifted by its own override, or by FORCE_DISK=1, which lifted all three before 3.21.0
allowed() {
  [[ ${!1:-} == 1 || ${FORCE_DISK:-} == 1 ]]
}

# These read lsblk into a variable before grep: piped into grep -q, lsblk can be cut off when
# grep stops at the first match, and under pipefail a match then reads as none. A disk that can't
# be read is refused, since what's on it isn't known.
holds_installer_image() {
  local fstypes
  fstypes=$(lsblk -nro FSTYPE -- "$1") || die "lsblk can't read $1"
  grep -qx iso9660 <<<"$fstypes"
}

# disko runs vgremove -f or zpool destroy -f on these, which also wipes the rest of the
# group or pool on other disks. A btrfs filesystem on several disks only loses this one, but
# unless it keeps two copies of everything that breaks it.
storage_member() {
  local fstypes
  # called in a subshell, so its caller has to stop
  fstypes=$(lsblk -nro FSTYPE -- "$1") || return 2
  if grep -qx LVM2_member <<<"$fstypes"; then
    echo "an LVM volume group"
  elif grep -qx zfs_member <<<"$fstypes"; then
    echo "a ZFS pool"
  elif grep -qE '^[a-z]+_raid_member$' <<<"$fstypes"; then
    echo "a RAID array"
  else
    shares_btrfs "$1" || return
    echo "a btrfs filesystem on several disks"
  fi
}

# each disk of a btrfs filesystem has its UUID; nothing in the type says there are others
shares_btrfs() {
  local uuids own all
  uuids=$(
    set -o pipefail
    lsblk -nro FSTYPE,UUID -- "$1" | awk '$1 == "btrfs" && $2 { print $2 }'
  ) || return 2
  [[ -n $uuids ]] || return 1
  own=$(lsblk -nrpo NAME -- "$1") && all=$(lsblk -nrpo NAME,FSTYPE,UUID) || return 2
  awk 'FILENAME == ARGV[1] { uuid[$1]; next } FILENAME == ARGV[2] { own[$1]; next }
    $2 == "btrfs" && $3 in uuid && !($1 in own) { found = 1 }
    END { exit !found }' <(echo "$uuids") <(echo "$own") <(echo "$all")
}

disk_in_use() {
  local mounts types
  mounts=$(lsblk -nro MOUNTPOINTS "$1") || die "lsblk can't read $1"
  grep -q . <<<"$mounts" && return 0
  types=$(lsblk -nro TYPE "$1") || die "lsblk can't read $1"
  grep -qE '^(crypt|lvm|raid)' <<<"$types"
}

# A name like /dev/sdb goes to whichever disk shows up second, so a disk plugged in or out
# between choosing and erasing can change what it points at. These don't change; the physical
# path tells apart two of the same model that report no serial, unless one is plugged in where the
# other was. The screens run this to show the disk, and install.sh runs it again right before
# erasing and compares the two as text. It fails when the disk or where it's plugged in can't be read.
disk_identity() {
  local seen path
  seen=$(lsblk -dbP -o SERIAL,WWN,SIZE,MODEL -- "$1") || return 1
  path=$(udevadm info --query=property --property=ID_PATH --value --name="$1" 2>/dev/null) ||
    [[ $seen != 'SERIAL="" WWN="" '* ]] || return 1
  [[ -n $seen ]] || return 1
  printf '%s ID_PATH="%s"\n' "$seen" "$path"
}

# <disk> <identity>: stops when the disk isn't the one that had that identity
check_disk_identity() {
  local now
  now=$(disk_identity "$1") ||
    die "$1 can't be read any more, so there's no telling whether it's the disk that was chosen. Nothing was changed; choose the disk again"
  [[ $now == "$2" ]] ||
    die "$1 isn't the disk that was chosen any more; a disk was plugged in or out. Nothing was changed; choose the disk again"
}

# <disk> <identity>: building the system takes minutes, in which a disk can also be mounted, or
# one from an earlier install plugged in
check_before_erase() {
  validate_disk "$1"
  validate_partlabels "$1"
  check_disk_identity "$1" "$2"
}

# disko formats the partitions by these labels, and the new system finds them by them, so another
# disk that has them, from an earlier install, can be the one that's formatted or booted. There's
# no override: nothing else says which of the two disks is written to.
validate_partlabels() {
  local disk others
  disk=$(realpath "$1")
  others=$(
    set -o pipefail
    lsblk -nrpo PKNAME,PARTLABEL | awk -v disk="$disk" \
      '($2 == "disk-main-ESP" || $2 == "disk-main-luks") && $1 != disk { print $1 }' | sort -u | paste -sd ' '
  ) || die "lsblk can't read the partition labels"
  [[ -z $others ]] ||
    die "$others has partitions from an earlier Ephemeral Nix install, with the labels that are formatted and booted by, so it could be erased, or started instead of the new one. Detach it while installing"
}

# disko leaves a LUKS header it finds alone. The wipe before it covers the partitions on the disk,
# so after only the partition table was removed, the old header turns up at the start of the new
# partition, and with the same passphrase the old system behind it.
check_formatted() {
  local old
  old=$(ls -A "$1") || die "can't read $1"
  [[ -z $old ]] ||
    die "$1 still has files from an earlier install, so the disk wasn't formatted. Its partition table had been removed, but not what was on it. Trying again formats it"
}

# room for the 1G ESP and at least 8G for the system besides the swap file
validate_swap_fits() {
  local disk=$1 swap size swap_bytes
  swap=$2
  size=$(lsblk -dnbo SIZE -- "$disk") || die "lsblk can't read the size of $disk"
  swap_bytes=$(numfmt --from=iec -- "$swap") || die "can't read the swap size $swap"
  # 0 is refused too, and 16 is 16 bytes; mkswapfile would only say so once the disk is erased
  ((swap_bytes >= 64 * 1024 ** 2)) ||
    die "a $swap swap file is too small: give a size with its unit, such as 4G, and at least 64M"
  ((size - swap_bytes >= 9 * 1024 ** 3)) ||
    die "a $swap swap file leaves too little of $disk ($(numfmt --to=iec -- "$size")) for the system; make it smaller"
}

# the firmware only takes new Secure Boot keys in Setup Mode
setup_mode() {
  [[ $(od -An -tu1 -j4 -N1 /sys/firmware/efi/efivars/SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c 2>/dev/null | tr -d ' ') == 1 ]]
}

validate_flake_attr() {
  [[ $1 =~ ^[a-zA-Z][a-zA-Z0-9_-]*$ ]] ||
    die "invalid FLAKE_ATTR: $1"
}

require_uefi() {
  [[ -d /sys/firmware/efi ]] ||
    die "this PC started in legacy BIOS mode, and Ephemeral Nix needs UEFI. Restart, open the firmware settings, and boot the USB stick in UEFI mode. In a VM, turn on UEFI (OVMF)"
}

# Undoes what an earlier attempt left mounted or open, as recorded in $STATE, and nothing else.
# Without it the disk check refuses the same disk, and another disk can't open its cryptroot.
teardown() {
  [[ -f $STATE ]] || return 0
  local disk dev
  disk=$(<"$STATE")
  info "closing what the last attempt left open on $disk"
  while read -r dev; do
    if [[ $dev == /mnt/* ]]; then
      swapoff "$dev"
    fi
  done < <(swapon --show=NAME --noheadings)
  if findmnt /mnt >/dev/null; then
    [[ $(findmnt -no SOURCE /mnt) == /dev/mapper/cryptroot* ]] ||
      die "/mnt has something on it that the installer didn't mount; unmount it first"
    umount -R /mnt
  fi
  if cryptsetup status cryptroot >/dev/null 2>&1; then
    dev=$(cryptsetup status cryptroot | awk '$1 == "device:" { print $2 }')
    grep -qxF -- "$dev" <<<"$(lsblk -nlpo NAME "$disk")" ||
      die "cryptroot is open on $dev, which isn't on $disk; close it yourself if that's safe: sudo cryptsetup close cryptroot"
    cryptsetup close cryptroot
  fi
  rm -f "$STATE"
}

# ::stage lines tell the screens which step is running
stage() {
  STAGE_NAME=$1
  echo "::stage $1"
}

# For the EXIT trap: after any failure, die's included, says what state the disk is in. The error
# itself is above it, so these lines don't start with error:, which the screens look for.
report_failure() {
  local status=$?
  ((status)) || return 0
  case ${STAGE_NAME:-prepare} in
    prepare) info "stopped before changing anything on ${DISK:-the disk}" ;;
    partition) info "stopped while partitioning ${DISK:-the disk}, so it may be half formatted; trying again starts it over" ;;
    *) info "stopped with ${DISK:-the disk} formatted and mounted at /mnt; trying again closes it and starts over" ;;
  esac >&2
  echo "  the full output is in ${LOG:-/tmp/ephemeral-install.log}" >&2
}
