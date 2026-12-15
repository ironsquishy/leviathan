---
title: Install
description: Install Leviathan with the one-line installer, or by hand.
---

## One-line install

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh
```

Pin a version instead of `latest`:

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | LEVIATHAN_VERSION=v0.1.0 sh
```

## What you get

| Path | Purpose |
| --- | --- |
| `/usr/local/bin/leviathan` | The binary (UI embedded) |
| `/etc/leviathan/config.toml` | Config: listen address and data directory |
| `/var/lib/leviathan` | Database and game data |
| `/etc/systemd/system/leviathan.service` | systemd unit, runs as the `leviathan` user |

## Manual install

Every release on [GitHub Releases](https://github.com/ironsquishy/leviathan/releases) has `leviathan_linux_amd64.tar.gz`, `leviathan_linux_arm64.tar.gz` and `checksums.txt`.

```sh
curl -fsSLO https://github.com/ironsquishy/leviathan/releases/latest/download/leviathan_linux_amd64.tar.gz
curl -fsSLO https://github.com/ironsquishy/leviathan/releases/latest/download/checksums.txt
grep leviathan_linux_amd64.tar.gz checksums.txt | sha256sum -c
tar -xzf leviathan_linux_amd64.tar.gz leviathan
sudo install -m 0755 leviathan /usr/local/bin/leviathan
leviathan serve --addr :8080
```

## Config

```toml
addr = ":8080"
data_dir = "/var/lib/leviathan"
```

`LEVIATHAN_ADDR` and `LEVIATHAN_DATA_DIR` override the file. Restart after changes: `sudo systemctl restart leviathan`.
