#!/usr/bin/env bash
#
# Remote installer for vipps (Vipps MobilePay CLI). Run it directly:
#
#   curl -fsSL https://raw.githubusercontent.com/happenings-dk/vippsmobilepay-cli/main/scripts/install.sh | bash
#
# It installs the `vipps` binary and then wires the vippsmobilepay-cli skill into
# every coding agent on the machine (vipps skill install). Resolution order:
#   1. prebuilt release asset for this OS/arch (no toolchain needed)
#   2. go install …/cmd/vipps@latest   (if Go is available)
#   3. build from a temporary clone     (if Go + git are available)

set -euo pipefail

REPO="${VIPPS_CLI_REPO:-happenings-dk/vippsmobilepay-cli}"
INSTALL_DIR="${VIPPS_CLI_BINDIR:-$HOME/.local/bin}"
BIN="${INSTALL_DIR}/vipps"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

say() { printf '%s\n' "$*"; }
die() { printf 'error: %s\n' "$*" >&2; exit 1; }

detect_platform() {
  local os arch
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64) arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
  esac
  echo "$os" "$arch"
}

install_from_release() {
  command -v curl >/dev/null 2>&1 || return 1
  read -r os arch < <(detect_platform)

  local api json url
  api="https://api.github.com/repos/${REPO}/releases/latest"
  json="$(curl -fsSL "$api" 2>/dev/null)" || return 1

  url="$(printf '%s' "$json" | grep -oE '"browser_download_url": *"[^"]+"' | sed -E 's/.*"(https[^"]+)"/\1/' \
        | grep -iE "${os}.*${arch}.*\.(tar\.gz|zip)$|${arch}.*${os}.*\.(tar\.gz|zip)$" | head -n1)"
  [ -n "$url" ] || return 1

  say "Downloading release asset: $(basename "$url")"
  local archive="${TMP}/$(basename "$url")"
  curl -fsSL "$url" -o "$archive" || return 1

  mkdir -p "$INSTALL_DIR"
  case "$archive" in
    *.zip) (cd "$TMP" && unzip -o "$archive" >/dev/null) ;;
    *.tar.gz) (cd "$TMP" && tar -xzf "$archive") ;;
  esac
  local found
  found="$(find "$TMP" -type f -name vipps | head -n1)"
  [ -n "$found" ] || return 1
  install -m 0755 "$found" "$BIN"
  return 0
}

install_via_go() {
  command -v go >/dev/null 2>&1 || return 1
  say "Installing via go install ${REPO}/cmd/vipps@latest"
  GOBIN="$INSTALL_DIR" go install "${REPO}/cmd/vipps@latest" || return 1
  return 0
}

install_from_source() {
  command -v go >/dev/null 2>&1 || return 1
  command -v git >/dev/null 2>&1 || return 1
  say "Building from source"
  git clone --depth 1 "https://github.com/${REPO}.git" "${TMP}/src" >/dev/null 2>&1 || return 1
  mkdir -p "$INSTALL_DIR"
  ( cd "${TMP}/src" && go build -o "$BIN" ./cmd/vipps ) || return 1
  return 0
}

say "Installing vipps from ${REPO}..."
if install_from_release; then
  say "Installed prebuilt binary -> $BIN"
elif install_via_go; then
  say "Installed via go -> $BIN"
elif install_from_source; then
  say "Built from source -> $BIN"
else
  die "could not install vipps (need a release asset, or Go to build). See https://github.com/${REPO}"
fi

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) say "note: $INSTALL_DIR is not on your PATH — add it to use 'vipps' directly." ;;
esac

"$BIN" skill install || say "note: skill install skipped"

say ""
say "vipps installed. Run 'vipps login' to authenticate, then 'vipps --help'."
