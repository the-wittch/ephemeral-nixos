# shellcheck shell=bash
# shellcheck disable=SC2016 # the fakes are written out as they are, expanded when they run
# Runs common.sh's checks and teardown against fake lsblk, findmnt, swapon and cryptsetup, so
# what they refuse and what they undo is tested without root or a disk. Called by
# modules/tests/scripts.nix with COMMON pointing at scripts/common.sh.
set -euo pipefail

work=$(mktemp -d)
fakes=$work/bin
mkdir -p "$fakes"
export CALLS=$work/calls
export PATH=$fakes:$PATH

fake() {
  printf '#!%s\n%s\n' "$(command -v bash)" "$2" >"$fakes/$1"
  chmod +x "$fakes/$1"
}
fake lsblk '
[[ -z ${FAKE_LSBLK_FAILS:-} || "$*" != *$FAKE_LSBLK_FAILS* ]] || exit 32
case "$*" in
  *PKNAME,PARTLABEL*) printf "%b" "${FAKE_LABELS:-}" ;;
  *-dnbo\ SIZE*) echo "$FAKE_SIZE" ;;
  *NAME,FSTYPE,UUID*) printf "%b" "${FAKE_ALL_UUIDS:-}" ;;
  *FSTYPE,UUID*) printf "%b" "${FAKE_UUIDS:-}" ;;
  *FSTYPE*) printf "%b" "${FAKE_FSTYPES:-}" ;;
  *MOUNTPOINTS*) printf "%b" "${FAKE_MOUNTS:-}" ;;
  *-ndo\ TYPE*) echo "${FAKE_KIND:-disk}" ;;
  *-nro\ TYPE*) printf "%b" "${FAKE_TYPES:-disk\n}" ;;
  *-nlpo\ NAME* | *-nrpo\ NAME*) printf "/dev/vda\n/dev/vda1\n/dev/vda2\n" ;;
  *-dbP*) echo "SERIAL=\"${FAKE_SERIAL:-}\" WWN=\"\" SIZE=\"68719476736\" MODEL=\"Same Disk\"" ;;
esac'
fake udevadm '[[ -z ${FAKE_UDEV_FAILS:-} ]] || exit 1; echo "${FAKE_ID_PATH:-}"'
fake realpath 'echo "$1"'
fake swapon 'printf "%b" "${FAKE_SWAPS:-}"'
fake swapoff 'echo "swapoff $*" >>"$CALLS"'
fake findmnt '[[ -n ${FAKE_MNT:-} ]] || exit 1; [[ $1 == -no ]] && echo "$FAKE_MNT"; exit 0'
fake umount 'echo "umount $*" >>"$CALLS"'
fake cryptsetup '
case $1 in
  status) [[ -n ${FAKE_CRYPT:-} ]] || exit 4; printf "  type: LUKS2\n  device:  %s\n" "$FAKE_CRYPT" ;;
  close) echo "cryptsetup close $2" >>"$CALLS" ;;
esac'

failures=0
# a name, then the shell code to run with common.sh loaded, then whether it has to succeed
expect() {
  local name=$1 code=$2 want=$3 got=0
  : >"$CALLS"
  bash -c "set -euo pipefail; source '$COMMON'; $code" >"$work/out" 2>&1 || got=1
  if [[ $want == succeeds && $got == 0 || $want == fails && $got == 1 ]]; then
    echo "ok: $name"
  else
    echo "FAIL: $name ($want, but it didn't)" >&2
    sed 's/^/  /' "$work/out" >&2
    failures=$((failures + 1))
  fi
}
called() { grep -qxF -- "$1" "$CALLS"; }

expect "disk identity has the physical path" \
  "[[ \$(FAKE_ID_PATH=pci-0000:00:14.0-usb-0:2:1.0-scsi-0:0:0:0 disk_identity /dev/sdb) == 'SERIAL=\"\" WWN=\"\" SIZE=\"68719476736\" MODEL=\"Same Disk\" ID_PATH=\"pci-0000:00:14.0-usb-0:2:1.0-scsi-0:0:0:0\"' ]]" succeeds
expect "two disks of the same model with no serial tell apart by where they're plugged in" \
  "[[ \$(FAKE_ID_PATH=pci-a disk_identity /dev/sdb) != \$(FAKE_ID_PATH=pci-b disk_identity /dev/sdb) ]]" succeeds

expect "apps with a quote refused" "validate_apps 'glow \"x'" fails

expect "a mounted disk is in use" "FAKE_MOUNTS='/iso\n' disk_in_use /dev/sda" succeeds
expect "an open LUKS disk is in use" "FAKE_TYPES='disk\npart\ncrypt\n' disk_in_use /dev/sdb" succeeds
expect "an idle disk isn't in use" "FAKE_MOUNTS='\n\n' disk_in_use /dev/vda" fails
expect "an installer image is found unmounted" "FAKE_FSTYPES='iso9660\niso9660\n' holds_installer_image /dev/sda" succeeds
expect "a normal disk holds no installer image" "FAKE_FSTYPES='\nvfat\ncrypto_LUKS\n' holds_installer_image /dev/vda" fails
# more than a pipe holds after the match, so grep -q always stops before lsblk is done
long=$(printf 'vfat\\n%.0s' {1..20000})
expect "an installer image is found among many partitions" "FAKE_FSTYPES='iso9660\n$long' holds_installer_image /dev/sda" succeeds
expect "a disk with many mounts is in use" "FAKE_MOUNTS='/iso\n${long//vfat//m}' disk_in_use /dev/sda" succeeds
expect "an LVM member is found" "[[ \$(FAKE_FSTYPES='\nLVM2_member\n' storage_member /dev/vda) == 'an LVM volume group' ]]" succeeds
expect "a ZFS member is found" "[[ \$(FAKE_FSTYPES='\nvfat\nzfs_member\n' storage_member /dev/vda) == 'a ZFS pool' ]]" succeeds
expect "an md RAID member is found" "[[ \$(FAKE_FSTYPES='\nlinux_raid_member\n' storage_member /dev/vda) == 'a RAID array' ]]" succeeds
expect "a firmware RAID member is found" "FAKE_FSTYPES='isw_raid_member\n' storage_member /dev/vda" succeeds
expect "a plain disk isn't a member" "FAKE_FSTYPES='\nvfat\ncrypto_LUKS\nntfs\n' storage_member /dev/vda" fails
btrfs="FAKE_FSTYPES='\nbtrfs\n' FAKE_UUIDS='\nvfat AB12\nbtrfs one\n'"
expect "a btrfs filesystem that's also on another disk is found" \
  "export $btrfs FAKE_ALL_UUIDS='/dev/vda\n/dev/vda2 btrfs one\n/dev/sdb btrfs one\n'; [[ \$(storage_member /dev/vda) == 'a btrfs filesystem on several disks' ]]" succeeds
expect "btrfs on this disk alone isn't a member" \
  "export $btrfs FAKE_ALL_UUIDS='/dev/vda\n/dev/vda1 btrfs one\n/dev/vda2 btrfs one\n/dev/sdb btrfs two\n/dev/sdc ext4 one\n'; storage_member /dev/vda" fails

overrides=(ALLOW_DISK_IN_USE ALLOW_INSTALLER_IMAGE ALLOW_STORAGE_MEMBER)
for o in "${overrides[@]}"; do
  expect "$o=1 lifts its own refusal" "$o=1 allowed $o" succeeds
  expect "nothing set lifts $o's refusal" "allowed $o" fails
  expect "$o=yes isn't 1, so it lifts nothing" "$o=yes allowed $o" fails
  expect "FORCE_DISK=1 still lifts $o's refusal" "FORCE_DISK=1 allowed $o" succeeds
  for other in "${overrides[@]}"; do
    [[ $other == "$o" ]] || expect "$o=1 doesn't lift $other's refusal" "$o=1 allowed $other" fails
  done
done

# validate_disk itself, each refusal with a disk that's fine otherwise
disk="is_block() { true; }; validate_disk /dev/vda"
expect "a free disk is accepted" "$disk" succeeds
expect "something that isn't a block device is refused" "validate_disk $work/none" fails
expect "a partition is refused" "FAKE_KIND=part; export FAKE_KIND; $disk" fails
expect "an LVM volume is refused" "FAKE_KIND=lvm; export FAKE_KIND; $disk" fails
declare -A refusals=(
  [ALLOW_DISK_IN_USE]="FAKE_MOUNTS='/home\n'"
  [ALLOW_INSTALLER_IMAGE]="FAKE_FSTYPES='iso9660\n'"
  [ALLOW_STORAGE_MEMBER]="FAKE_FSTYPES='LVM2_member\n'"
)
for o in "${overrides[@]}"; do
  expect "validate_disk refuses what $o is for" "export ${refusals[$o]}; $disk" fails
  expect "$o=1 gets validate_disk past it" "export ${refusals[$o]} $o=1; $disk" succeeds
done
spanning="FAKE_UUIDS='btrfs one\n' FAKE_ALL_UUIDS='/dev/vda btrfs one\n/dev/sdb btrfs one\n'"
expect "validate_disk refuses btrfs on several disks" "export $spanning; $disk" fails
expect "btrfs is refused when the other disks can't be read" "export $spanning FAKE_LSBLK_FAILS=NAME,FSTYPE; $disk" fails
expect "ALLOW_STORAGE_MEMBER=1 gets validate_disk past it" "export $spanning ALLOW_STORAGE_MEMBER=1; $disk" succeeds
expect "the disk that was chosen is accepted" "FAKE_ID_PATH=a; export FAKE_ID_PATH; check_disk_identity /dev/sdb \"\$(disk_identity /dev/sdb)\"" succeeds
expect "another disk under the same name is refused" "check_disk_identity /dev/sdb \"\$(FAKE_ID_PATH=a disk_identity /dev/sdb)\"" fails

expect "a disk lsblk can't read has no identity" "FAKE_LSBLK_FAILS=SERIAL; export FAKE_LSBLK_FAILS; disk_identity /dev/sdb" fails
expect "without a serial, not knowing where it's plugged in is no identity" "FAKE_UDEV_FAILS=1; export FAKE_UDEV_FAILS; disk_identity /dev/sdb" fails
expect "a serial is enough without it" "FAKE_UDEV_FAILS=1 FAKE_SERIAL=S1; export FAKE_UDEV_FAILS FAKE_SERIAL; disk_identity /dev/sdb" succeeds
for what in MOUNTPOINTS FSTYPE '-nro TYPE' '-ndo TYPE'; do
  expect "a disk whose ${what#* } can't be read is refused" "FAKE_LSBLK_FAILS='$what'; export FAKE_LSBLK_FAILS; $disk" fails
done
expect "partition labels that can't be read are refused" "FAKE_LSBLK_FAILS=PARTLABEL validate_partlabels /dev/vda" fails
# docs/manual-install.md runs these from a shell without pipefail
expect "partition labels that can't be read are refused without pipefail too" "set +o pipefail; FAKE_LSBLK_FAILS=PARTLABEL validate_partlabels /dev/vda" fails
expect "btrfs UUIDs that can't be read are refused without pipefail too" "set +o pipefail; FAKE_LSBLK_FAILS=FSTYPE,UUID; export FAKE_LSBLK_FAILS; $disk" fails

# what install.sh runs last, after building the system for minutes; the erase is a stand-in
erase="is_block() { true; }; export FAKE_SERIAL=S1; id=\$(disk_identity /dev/vda); CHANGE; check_before_erase /dev/vda \"\$id\"; echo erased >>\"\$CALLS\""
expect "the disk as it was is erased" "${erase/CHANGE/:}" succeeds
called erased || {
  echo "FAIL: the stand-in erase didn't run" >&2
  failures=$((failures + 1))
}
declare -A changes=(
  [replaced]="export FAKE_SERIAL=S2"
  [removed]="is_block() { false; }"
  [unreadable]="export FAKE_LSBLK_FAILS=SERIAL"
  [mounted]="export FAKE_MOUNTS='/data\n'"
  [opened]="export FAKE_TYPES='disk\ncrypt\n'"
  ['added to a volume group']="export FAKE_FSTYPES='LVM2_member\n'"
  ['joined by an earlier install']="export FAKE_LABELS='/dev/sdb disk-main-luks\n'"
)
for c in "${!changes[@]}"; do
  expect "a disk $c while the system was being built is refused" "${erase/CHANGE/${changes[$c]}}" fails
  ! called erased || {
    echo "FAIL: the disk $c was erased" >&2
    failures=$((failures + 1))
  }
done

labels='/dev/vda disk-main-ESP\n/dev/vda disk-main-luks\n'
expect "the disk's own partition labels are fine" "FAKE_LABELS='$labels' validate_partlabels /dev/vda" succeeds
expect "another disk with the same labels is refused" "FAKE_LABELS='$labels/dev/sdb disk-main-luks\n' validate_partlabels /dev/vda" fails
expect "no variable lets it through, since disko formats by label" "FORCE_DISK=1 ALLOW_SAME_PARTLABELS=1 FAKE_LABELS='$labels/dev/sdb disk-main-luks\n' validate_partlabels /dev/vda" fails

gib=$((1024 ** 3))
expect "4G swap fits on 20G" "FAKE_SIZE=$((20 * gib)) validate_swap_fits /dev/vda 4G" succeeds
expect "16G swap on 20G is refused" "FAKE_SIZE=$((20 * gib)) validate_swap_fits /dev/vda 16G" fails
expect "8G swap on exactly 17G fits" "FAKE_SIZE=$((17 * gib)) validate_swap_fits /dev/vda 8G" succeeds

for swap in 0 16 0G 1M; do
  expect "a $swap swap file is refused" "FAKE_SIZE=$((20 * gib)) validate_swap_fits /dev/vda $swap" fails
done
expect "a layout other than plain us gets the passphrase warning" "[[ -z \$(warn_luks_layout us '') && \$(warn_luks_layout us dvorak) == *'us (dvorak)'* && \$(warn_luks_layout de '') == *\"'de'\"* ]]" succeeds

ask="ask_password alice; [[ \$REPLY == 'correct horse' ]]"
expect "the login password is asked for twice" "{ $ask; } <<<'correct horse
correct horse'" succeeds
expect "a mistyped login password is asked for again" "{ $ask; } <<<'correct horse
correct hose
correct horse
correct horse'" succeeds
expect "an empty login password is asked for again" "{ $ask; } <<<'
correct horse
correct horse'" succeeds
expect "a login password typed once is refused" "ask_password alice <<<'correct horse'" fails

mkdir -p "$work/fresh" "$work/old/etc"
expect "an empty /persist after partitioning is accepted" "check_formatted $work/fresh" succeeds
expect "files from an earlier install in /persist are refused" "check_formatted $work/old" fails
expect "a /persist that can't be read is refused" "check_formatted $work/none" fails

state=$work/state
ours="STATE=$state; printf '/dev/vda\n' >$state"
expect "teardown with nothing recorded does nothing" "STATE=$work/none FAKE_MNT=/dev/sdb1 teardown; [[ ! -s \$CALLS ]]" succeeds
expect "teardown closes what the last attempt opened" \
  "$ours; FAKE_SWAPS='/mnt/.swapvol/swapfile\n/dev/zram0\n' FAKE_MNT='/dev/mapper/cryptroot[/root]' FAKE_CRYPT=/dev/vda2 teardown; [[ ! -e $state ]]" succeeds
if called "swapoff /mnt/.swapvol/swapfile" && called "umount -R /mnt" && called "cryptsetup close cryptroot" && ! grep -q zram "$CALLS"; then
  echo "ok: teardown turned off only the swap under /mnt, unmounted and closed"
else
  echo "FAIL: teardown didn't undo the right things" >&2
  failures=$((failures + 1))
fi
expect "teardown refuses /mnt mounted from somewhere else" "$ours; FAKE_MNT=/dev/sdb1 teardown" fails
expect "teardown refuses cryptroot on another disk" "$ours; FAKE_CRYPT=/dev/sdb2 teardown" fails
expect "teardown with everything already closed forgets the record" "$ours; teardown; [[ ! -e $state ]]" succeeds

for s in prepare:'before changing anything' partition:'half formatted' install:'formatted and mounted at /mnt'; do
  for how in false "die 'no root-blank'"; do
    expect "$how in ${s%%:*} says '${s#*:}'" \
      "DISK=/dev/vda; trap report_failure EXIT; stage ${s%%:*} >/dev/null; $how" fails
    grep -qF "${s#*:}" "$work/out" || {
      echo "FAIL: the $s failure said: $(cat "$work/out")" >&2
      failures=$((failures + 1))
    }
  done
done
expect "a finished install doesn't say it stopped" "trap report_failure EXIT; stage install" succeeds
if grep -q stopped "$work/out"; then
  echo "FAIL: it said: $(cat "$work/out")" >&2
  failures=$((failures + 1))
fi

# where DNS goes, from the variables; the id alone picks Control D, as before it was an ENCRYPTED_DNS
settle='FINGERPRINT=false SECURE_BOOT=false SERVER=false SSH_KEYS=; settle_answers; [[ $ENCRYPTED_DNS/$CONTROLD_RESOLVER =='
expect "a Control D id alone picks Control D" "PROFILE=full CONTROLD_RESOLVER=abcd; $settle controld/abcd ]]" succeeds
expect "so does one with ENCRYPTED_DNS=controld" "PROFILE=full CONTROLD_RESOLVER=abcd ENCRYPTED_DNS=controld; $settle controld/abcd ]]" succeeds
expect "Control D without an id is refused" "PROFILE=full ENCRYPTED_DNS=controld; $settle controld/ ]]" fails
expect "a Control D id next to another DNS is refused" "PROFILE=full CONTROLD_RESOLVER=abcd ENCRYPTED_DNS=quad9; $settle quad9/abcd ]]" fails
expect "the small install has no Control D" "PROFILE=minimal CONTROLD_RESOLVER=abcd ENCRYPTED_DNS=controld; $settle none/ ]]" succeeds
expect "but it has the others" "PROFILE=minimal ENCRYPTED_DNS=quad9; $settle quad9/ ]]" succeeds

if ((failures)); then
  echo "$failures failed" >&2
  exit 1
fi
