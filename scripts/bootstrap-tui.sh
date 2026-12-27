#!/usr/bin/env bash
# The menus. It needs a tty, so don't pipe it into bash.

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

if [[ ! -t 0 || ! -t 1 ]]; then
  die "no terminal: download the script and run it, or use bootstrap.sh instead"
fi

DISK="${DISK:-${1:-}}"
if [[ -n $DISK ]]; then
  [[ -b $DISK ]] || die "not a block device: $DISK"
  info "the menus ask for the disk themselves; $DISK is only for the plain questions, if they can't start"
fi
export DISK

get_flake

exec "$FLAKE_ROOT/scripts/tui.sh"
