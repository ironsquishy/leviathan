#!/bin/sh
# Installs or upgrades Leviathan on a Linux machine with systemd and Docker.
#
#   curl -fsSL https://raw.githubusercontent.com/ironsquishy/leviathan/main/install.sh | sudo sh
#
# Pin a version with LEVIATHAN_VERSION=v0.1.0. Running it again upgrades
# the binary and keeps your config and data.
#
# Or install an archive you copied over yourself (from make dist):
#
#   sudo LEVIATHAN_ARCHIVE=./leviathan_linux_amd64.tar.gz sh install.sh
#
# A checksums.txt next to the archive is checked if it's there.
set -eu

REPO="ironsquishy/leviathan"
VERSION="${LEVIATHAN_VERSION:-latest}"
ARCHIVE="${LEVIATHAN_ARCHIVE:-}"
BIN=/usr/local/bin/leviathan
CONFIG_DIR=/etc/leviathan
DATA_DIR=/var/lib/leviathan
UNIT=/etc/systemd/system/leviathan.service

say() { printf '\033[1;36m==>\033[0m %s\n' "$*"; }
die() { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }

# --- Checks -------------------------------------------------------------

[ "$(id -u)" -eq 0 ] || die "run as root, e.g. curl -fsSL ... | sudo sh"
[ "$(uname -s)" = "Linux" ] || die "Leviathan installs on Linux only"
command -v systemctl >/dev/null 2>&1 || die "systemd is required"
command -v curl >/dev/null 2>&1 || die "curl is required"
command -v docker >/dev/null 2>&1 || die "Docker is required: https://docs.docker.com/engine/install/"
getent group docker >/dev/null 2>&1 || die "the docker group is missing; is Docker installed from docker.com?"

case "$(uname -m)" in
	x86_64 | amd64) ARCH=amd64 ;;
	aarch64 | arm64) ARCH=arm64 ;;
	*) die "unsupported CPU: $(uname -m) (amd64 and arm64 are supported)" ;;
esac

ASSET="leviathan_linux_${ARCH}.tar.gz"

# --- Download (or copy) and verify --------------------------------------

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

if [ -n "$ARCHIVE" ]; then
	[ -f "$ARCHIVE" ] || die "no such file: $ARCHIVE"
	case "$(basename "$ARCHIVE")" in
	*"_$ARCH.tar.gz") ;;
	*) die "$ARCHIVE is not for this CPU; use leviathan_linux_$ARCH.tar.gz" ;;
	esac

	say "Installing from $ARCHIVE"
	cp "$ARCHIVE" "$TMP/$ASSET"
	SUMS="$(dirname "$ARCHIVE")/checksums.txt"
	if [ -f "$SUMS" ]; then
		cp "$SUMS" "$TMP/checksums.txt"
	else
		say "No checksums.txt next to it, so the check is skipped"
	fi
else
	if [ "$VERSION" = "latest" ]; then
		URL="https://github.com/$REPO/releases/latest/download"
	else
		URL="https://github.com/$REPO/releases/download/$VERSION"
	fi

	say "Downloading Leviathan ($VERSION, $ARCH)"
	curl -fsSL -o "$TMP/$ASSET" "$URL/$ASSET" || die "download failed: $URL/$ASSET"
	curl -fsSL -o "$TMP/checksums.txt" "$URL/checksums.txt" || die "download failed: $URL/checksums.txt"
fi

if [ -f "$TMP/checksums.txt" ]; then
	say "Checking the archive"
	# Keep only this file's line, so sha256sum doesn't look for the others.
	grep " $ASSET\$" "$TMP/checksums.txt" >"$TMP/sum.txt" || die "$ASSET is not in checksums.txt"
	(cd "$TMP" && sha256sum -c --quiet sum.txt) || die "checksum mismatch: the archive is damaged or was tampered with"
fi

tar -xzf "$TMP/$ASSET" -C "$TMP"

# --- Install ------------------------------------------------------------

if ! id leviathan >/dev/null 2>&1; then
	say "Creating the leviathan system user"
	useradd --system --home-dir "$DATA_DIR" --shell /usr/sbin/nologin leviathan
fi
# Lets Leviathan manage containers. This is as powerful as root.
usermod -aG docker leviathan

install -d -m 0750 -o leviathan -g leviathan "$DATA_DIR"
install -d -m 0755 "$CONFIG_DIR"

WAS_RUNNING=no
systemctl is-active --quiet leviathan && WAS_RUNNING=yes

install -m 0755 "$TMP/leviathan" "$BIN"
install -m 0644 "$TMP/packaging/leviathan.service" "$UNIT"

if [ ! -f "$CONFIG_DIR/config.toml" ]; then
	say "Writing $CONFIG_DIR/config.toml"
	cat >"$CONFIG_DIR/config.toml" <<CONF
# Leviathan settings. Restart after changes: sudo systemctl restart leviathan

# Only this machine can connect. Put an HTTPS reverse proxy (such as Caddy)
# in front to reach it from the internet: logins need HTTPS.
addr = "127.0.0.1:8080"

data_dir = "$DATA_DIR"

# Reverse proxies that may tell Leviathan a visitor's real IP address. Add
# yours if it runs on another machine or in a container.
trusted_proxies = ["127.0.0.1", "::1"]

# The address players type into a game to reach this machine. The dashboard
# shows it with each server's port, such as games.example.com:25565.
# public_address = "games.example.com"
CONF
fi

systemctl daemon-reload
if [ "$WAS_RUNNING" = yes ]; then
	say "Restarting Leviathan"
	systemctl restart leviathan
else
	systemctl enable --now leviathan
fi

# --- Done ---------------------------------------------------------------

say "Installed $("$BIN" version | head -n 1)"
cat <<DONE

Next steps:

  1. Create the first account (it becomes the Admiral):
       sudo -u leviathan leviathan user create <name>

  2. Make it reachable over HTTPS, for example with Caddy:
       caddy reverse-proxy --from games.example.com --to 127.0.0.1:8080

  Status:     systemctl status leviathan
  Logs:       journalctl -u leviathan -f
  Update:     sudo leviathan update
  Uninstall:  sudo leviathan uninstall
DONE