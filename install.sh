#!/usr/bin/env bash
#
# install.sh — build the `vipps` binary and install the vippsmobilepay-cli skill
# into every coding agent on this machine. The skill is embedded in the binary,
# so distribution is just `vipps skill install`.
#
#   ./install.sh              # build to $PREFIX/bin (default ~/.local), install skill
#   PREFIX=/usr/local ./install.sh
#   ./install.sh --skill-only # skip the build, just (re)install/update the skill
#   ./install.sh --uninstall  # remove the skill, then the binary

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREFIX="${PREFIX:-$HOME/.local}"
BIN_DIR="${PREFIX}/bin"
BIN="${BIN_DIR}/vipps"

SKILL_ONLY=0
UNINSTALL=0
for arg in "$@"; do
  case "$arg" in
    --skill-only) SKILL_ONLY=1 ;;
    --uninstall)  UNINSTALL=1 ;;
    *) echo "unknown flag: $arg" >&2; exit 2 ;;
  esac
done

build_binary() {
  command -v go >/dev/null 2>&1 || { echo "error: Go is required to build vipps" >&2; exit 1; }
  mkdir -p "$BIN_DIR"
  local version
  version="$(git -C "$SCRIPT_DIR" describe --tags --always 2>/dev/null || echo dev)"
  echo "Building vipps ($version) -> $BIN"
  ( cd "$SCRIPT_DIR" && go build -ldflags "-X github.com/happenings-dk/vippsmobilepay-cli/internal/cli.version=${version}" -o "$BIN" ./cmd/vipps )
}

# vipps_bin echoes a runnable vipps: the freshly built one, or one on PATH.
vipps_bin() {
  if [ -x "$BIN" ]; then echo "$BIN"; elif command -v vipps >/dev/null 2>&1; then command -v vipps; else echo ""; fi
}

if [ "$UNINSTALL" = 1 ]; then
  v="$(vipps_bin)"
  [ -n "$v" ] && "$v" skill uninstall || true
  rm -f "$BIN" && echo "removed $BIN" || true
  echo "Uninstalled."
  exit 0
fi

if [ "$SKILL_ONLY" = 0 ]; then
  build_binary
  case ":$PATH:" in
    *":$BIN_DIR:"*) ;;
    *) echo "note: $BIN_DIR is not on your PATH — add it to use 'vipps' directly." ;;
  esac
fi

v="$(vipps_bin)"
if [ -z "$v" ]; then
  echo "error: vipps binary not found; run without --skill-only to build it first" >&2
  exit 1
fi
"$v" skill install

echo
echo "vipps is ready. Run 'vipps login' to authenticate, then 'vipps --help'."
