#!/bin/sh
# Leviathan installer: install, update or uninstall the Leviathan daemon.
#
#   curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- update
#   curl -fsSL .../install.sh | sh -s -- uninstall [--purge]
#
# Environment:
#   LEVIATHAN_VERSION   release tag to install, e.g. v0.1.0 (default: latest)
#   LEVIATHAN_REPO      GitHub repo to download from (default: ironsquishy/leviathan)
#   LEVIATHAN_BASE_URL  download assets from this URL instead of GitHub (mirrors, testing)
#
# Read this file before piping it to sh. It only touches the paths below.

set -eu

REPO="${LEVIATHAN_REPO:-ironsquishy/leviathan}"
VERSION="${LEVIATHAN_VERSION:-latest}"

BIN_PATH="/usr/local/bin/leviathan"
CONFIG_DIR="/etc/leviathan"
CONFIG_FILE="$CONFIG_DIR/config.toml"
DATA_DIR="/var/lib/leviathan"
UNIT_FILE="/etc/systemd/system/leviathan.service"
SERVICE_USER="leviathan"

# ---------------------------------------------------------------- output ---

if [ -t 1 ]; then
  C_CYAN="$(printf '\033[36m')"; C_AMBER="$(printf '\033[33m')"
  C_RED="$(printf '\033[31m')"; C_DIM="$(printf '\033[2m')"; C_OFF="$(printf '\033[0m')"
else
  C_CYAN=""; C_AMBER=""; C_RED=""; C_DIM=""; C_OFF=""
fi

say()  { printf '%s>>%s %s\n' "$C_CYAN" "$C_OFF" "$*"; }
warn() { printf '%s!!%s %s\n' "$C_AMBER" "$C_OFF" "$*" >&2; }
die()  { printf '%sxx%s %s\n' "$C_RED" "$C_OFF" "$*" >&2; exit 1; }

# ---------------------------------------------------------------- checks ---

need() { command -v "$1" >/dev/null 2>&1 || die "missing required command: $1"; }

setup_sudo() {
  if [ "$(id -u)" -eq 0 ]; then
    SUDO=""
  elif command -v sudo >/dev/null 2>&1; then
    SUDO="sudo"
    say "Some steps need root; you may be asked for your sudo password."
  else
    die "run as root, or install sudo"
  fi
}

detect_platform() {
  [ "$(uname -s)" = "Linux" ] || die "Leviathan runs on Linux only (found $(uname -s))"

  case "$(uname -m)" in
    x86_64 | amd64) ARCH="amd64" ;;
    aarch64 | arm64) ARCH="arm64" ;;
    *) die "unsupported CPU architecture: $(uname -m)" ;;
  esac

  command -v systemctl >/dev/null 2>&1 || die "systemd is required"
}

check_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    warn "Docker is not installed. Leviathan runs game servers in Docker."
    warn "Install it first: https://docs.docker.com/engine/install/"
    die "aborting"
  fi
}

# -------------------------------------------------------------- download ---

fetch() { # fetch <url> <dest>
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 -o "$2" "$1"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$2" "$1"
  else
    die "need curl or wget"
  fi
}

release_url() { # release_url <asset>
  if [ -n "${LEVIATHAN_BASE_URL:-}" ]; then
    printf '%s/%s' "${LEVIATHAN_BASE_URL%/}" "$1"
  elif [ "$VERSION" = "latest" ]; then
    printf 'https://github.com/%s/releases/latest/download/%s' "$REPO" "$1"
  else
    printf 'https://github.com/%s/releases/download/%s/%s' "$REPO" "$VERSION" "$1"
  fi
}

download_binary() {
  need tar
  need sha256sum

  TMP="$(mktemp -d)"
  trap 'rm -rf "$TMP"' EXIT INT TERM

  asset="leviathan_linux_${ARCH}.tar.gz"
  say "Downloading $asset ($VERSION)"
  fetch "$(release_url "$asset")" "$TMP/$asset" || die "download failed: $asset"
  fetch "$(release_url checksums.txt)" "$TMP/checksums.txt" || die "download failed: checksums.txt"

  say "Verifying SHA256 checksum"
  (cd "$TMP" && grep " $asset\$" checksums.txt | sha256sum -c --status) \
    || die "checksum mismatch for $asset; refusing to install"

  tar -xzf "$TMP/$asset" -C "$TMP" leviathan
}

# --------------------------------------------------------------- install ---

create_user() {
  if ! id "$SERVICE_USER" >/dev/null 2>&1; then
    say "Creating system user '$SERVICE_USER'"
    $SUDO useradd --system --home-dir "$DATA_DIR" --shell /usr/sbin/nologin "$SERVICE_USER"
  fi
  # Docker socket access lets the daemon manage game containers.
  if getent group docker >/dev/null 2>&1; then
    $SUDO usermod -aG docker "$SERVICE_USER"
  fi
}

write_config() {
  $SUDO install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR"
  $SUDO install -d -m 0755 "$CONFIG_DIR"

  if [ -f "$CONFIG_FILE" ]; then
    say "Keeping existing $CONFIG_FILE"
    return
  fi

  say "Writing $CONFIG_FILE"
  $SUDO tee "$CONFIG_FILE" >/dev/null <<CONF
# Leviathan configuration. Environment variables LEVIATHAN_ADDR and
# LEVIATHAN_DATA_DIR override these values.
addr = ":8080"
data_dir = "$DATA_DIR"
CONF
  $SUDO chmod 0644 "$CONFIG_FILE"
}

write_unit() {
  say "Writing $UNIT_FILE"
  $SUDO tee "$UNIT_FILE" >/dev/null <<UNIT
[Unit]
Description=Leviathan game server dashboard
Documentation=https://github.com/$REPO
After=network-online.target docker.service
Wants=network-online.target
Requires=docker.service

[Service]
Type=simple
User=$SERVICE_USER
Group=$SERVICE_USER
SupplementaryGroups=docker
ExecStart=$BIN_PATH serve --config $CONFIG_FILE
Restart=on-failure
RestartSec=5

# Hardening
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=$DATA_DIR

[Install]
WantedBy=multi-user.target
UNIT
  $SUDO systemctl daemon-reload
}

do_install() {
  detect_platform
  check_docker
  setup_sudo
  download_binary

  first_install=true
  [ -x "$BIN_PATH" ] && first_install=false

  say "Installing binary to $BIN_PATH"
  $SUDO install -m 0755 "$TMP/leviathan" "$BIN_PATH"

  create_user
  write_config
  write_unit

  $SUDO systemctl enable leviathan >/dev/null 2>&1
  $SUDO systemctl restart leviathan

  version="$("$BIN_PATH" version 2>/dev/null || echo leviathan)"
  say "Installed: $version"
  say "Service running: systemctl status leviathan"
  printf '\n'

  if [ "$first_install" = true ]; then
    printf '%sNext: create the first account (the Admiral):%s\n' "$C_DIM" "$C_OFF"
    printf '  sudo -u %s %s user create <callsign> --config %s\n' "$SERVICE_USER" "$BIN_PATH" "$CONFIG_FILE"
    printf '%sThen open http://<this-machine>:8080%s\n' "$C_DIM" "$C_OFF"
  fi
}

# ------------------------------------------------------------- uninstall ---

do_uninstall() {
  setup_sudo
  purge=false
  [ "${1:-}" = "--purge" ] && purge=true

  if [ -f "$UNIT_FILE" ]; then
    say "Stopping and removing the service"
    $SUDO systemctl disable --now leviathan >/dev/null 2>&1 || true
    $SUDO rm -f "$UNIT_FILE"
    $SUDO systemctl daemon-reload
  fi

  $SUDO rm -f "$BIN_PATH"

  if [ "$purge" = true ]; then
    warn "Purging config, data and the '$SERVICE_USER' user"
    $SUDO rm -rf "$CONFIG_DIR" "$DATA_DIR"
    id "$SERVICE_USER" >/dev/null 2>&1 && $SUDO userdel "$SERVICE_USER"
    say "Leviathan removed completely. Game containers are left in Docker."
  else
    say "Leviathan removed. Kept $CONFIG_DIR and $DATA_DIR (use --purge to delete)."
  fi
}

# ------------------------------------------------------------------ main ---

usage() {
  cat <<USAGE
Usage: install.sh [install|update|uninstall [--purge]]

  install     Install or reinstall Leviathan (default). Keeps existing config and data.
  update      Same as install: replace the binary and restart the service.
  uninstall   Remove the binary and service. Add --purge to delete config, data and user.
USAGE
}

cmd="${1:-install}"
[ $# -gt 0 ] && shift

case "$cmd" in
  install | update | reinstall) do_install ;;
  uninstall) do_uninstall "$@" ;;
  -h | --help | help) usage ;;
  *) usage; exit 2 ;;
esac
