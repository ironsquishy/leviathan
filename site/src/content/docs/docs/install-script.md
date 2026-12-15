---
title: What the installer does
description: A plain-language walkthrough of install.sh, so you can trust it before piping it to sh.
---

Piping a script into `sh` means trusting it. Here is everything it does. [Read the full source](/install.sh).

## Steps

1. Checks for Linux, systemd and Docker, and detects `amd64` or `arm64`.

2. Downloads `leviathan_linux_<arch>.tar.gz` and `checksums.txt` from GitHub Releases.

3. Verifies the SHA256 checksum and **stops if it does not match**.

4. Installs the binary to `/usr/local/bin/leviathan`.

5. Creates a `leviathan` system user (no login shell) and adds it to the `docker` group.

6. Writes `/etc/leviathan/config.toml` only if it does not already exist.

7. Writes a hardened systemd unit (`NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome`, writes only to `/var/lib/leviathan`), then enables and restarts it.

## About the docker group

Membership in the `docker` group is effectively root on that host. Leviathan needs it to start and stop game containers. Run Leviathan on a machine dedicated to game hosting.

## Options

| Variable | Default | Purpose |
| --- | --- | --- |
| `LEVIATHAN_VERSION` | `latest` | Release tag to install, e.g. `v0.1.0` |
| `LEVIATHAN_REPO` | `ironsquishy/leviathan` | GitHub repo to download from |
| `LEVIATHAN_BASE_URL` | unset | Download from a mirror instead of GitHub |

## Download and read first

```sh
curl -fsSLO https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh
less install.sh
sh install.sh
```
