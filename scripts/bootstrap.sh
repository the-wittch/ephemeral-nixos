#!/usr/bin/env bash
# The plain questions, in install.sh. It reads its answers from the environment
# (docs/unattended.md) and asks for the rest.

set -euo pipefail

# --- the same in bootstrap.sh and bootstrap-tui.sh, since each is downloaded on its own;
# checks.contract fails when they differ
die() {
  echo "error: $*" >&2
  exit 1
}
info() { echo "==> $*"; }

SCRIPT_DIR=""
src=${BASH_SOURCE[0]:-}
if [[ -n $src && -f $src && $src != /dev/fd/* ]]; then
  SCRIPT_DIR=$(cd "$(dirname "$src")" && pwd)
fi
if [[ -n $SCRIPT_DIR && -f $SCRIPT_DIR/common.sh ]]; then
  # shellcheck source=common.sh
  source "$SCRIPT_DIR/common.sh"
fi

REPO_URL="${REPO_URL:-https://github.com/the-wittch/ephemeral-nixos.git}"
BRANCH="${TAG:-${BRANCH:-main}}"
EXPECTED_REV="${EXPECTED_REV:-}"

[[ $EUID -eq 0 ]] || die "need root: run it with sudo, as in the README"
[[ -d /sys/firmware/efi ]] || die "UEFI required (enable OVMF/UEFI in the VM/firmware)"

export NIX_CONFIG="${NIX_CONFIG-}
experimental-features = nix-command flakes
http2 = false
download-attempts = 5
connect-timeout = 10
"

# sets FLAKE_ROOT to the clone this script is in, or to a new one, and checks its commit
get_flake() {
  local got f
  FLAKE_ROOT=""
  if [[ -n $SCRIPT_DIR && -f $SCRIPT_DIR/../flake.nix ]]; then
    FLAKE_ROOT=$(cd "$SCRIPT_DIR/.." && pwd)
    info "local flake: $FLAKE_ROOT"
  else
    command -v git >/dev/null || die "git not found"
    FLAKE_ROOT=$(mktemp -d /tmp/nixos-flake.XXXXXX)
    info "cloning $REPO_URL (ref $BRANCH) → $FLAKE_ROOT"
    git clone --depth 1 --branch "$BRANCH" "$REPO_URL" "$FLAKE_ROOT" ||
      die "git clone failed (check URL/tag/branch and network)"
  fi

  for f in flake.nix scripts/common.sh scripts/install.sh scripts/tui.sh; do
    [[ -f $FLAKE_ROOT/$f ]] || die "$f missing in clone"
  done
  [[ -x $FLAKE_ROOT/scripts/install.sh && -x $FLAKE_ROOT/scripts/tui.sh ]] ||
    die "install.sh or tui.sh is not executable"

  # checked here, not by code from the clone being checked
  if [[ -n $EXPECTED_REV ]]; then
    [[ $EXPECTED_REV =~ ^[0-9a-fA-F]{40}$ ]] ||
      die "EXPECTED_REV must be the full 40-character commit hash"
    got=$(git -C "$FLAKE_ROOT" rev-parse HEAD)
    [[ $got == "${EXPECTED_REV,,}" ]] ||
      die "git rev mismatch: got $got, expected $EXPECTED_REV. Refusing to install."
    info "verified git rev $got"
  else
    info "warning: $BRANCH isn't checked against a commit; for that, set TAG and EXPECTED_REV as in the README"
  fi
}
# ---

DISK="${1:-${DISK:-}}"
[[ -n $DISK ]] || die "usage: bash -s -- /dev/vda"
if declare -F validate_disk >/dev/null; then
  validate_disk "$DISK"
else
  [[ -b $DISK ]] || die "not a block device: $DISK"
fi
export DISK

info "REPO_URL=$REPO_URL"
info "REF=$BRANCH"
[[ -n $EXPECTED_REV ]] && info "EXPECTED_REV=$EXPECTED_REV"
info "DISK=$DISK"

get_flake

info "about to erase $DISK; install.sh asks you to type its name first"
lsblk "$DISK" | sed 's/^/    /'

if [[ -t 0 ]]; then
  exec "$FLAKE_ROOT/scripts/install.sh"
fi
# bash reads this script from stdin, so only install.sh gets the tty
{ : </dev/tty; } 2>/dev/null || die "no terminal for the prompts (run from a console)"
exec "$FLAKE_ROOT/scripts/install.sh" </dev/tty
