---
title: Requirements
description: What the host machine needs before installing Leviathan.
---

| Item | Requirement |
| --- | --- |
| OS | Linux with systemd (Ubuntu 22.04+, Debian 12+, Fedora, Arch) |
| CPU | x86_64 (amd64) or arm64 |
| Docker | Docker Engine, running |
| Tools | `curl` or `wget`, `tar`, `sha256sum` (present on most distros) |
| Access | root or `sudo` |
| Port | `8080/tcp` for the dashboard, plus each game's own ports |

## Game servers need x86_64

Most dedicated game servers (anything installed through SteamCMD) ship only x86_64 builds. Leviathan itself runs on arm64, but use an x86_64 host if you plan to run Steam games.

## Install Docker

Follow Docker's official guide for your distro: [docs.docker.com/engine/install](https://docs.docker.com/engine/install/).

```sh
docker --version
systemctl is-active docker
```
