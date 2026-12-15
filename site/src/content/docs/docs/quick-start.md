---
title: Quick start
description: Install Leviathan and log in for the first time.
---

:::caution[Pre-release]
Leviathan is in early development (v0.x). Expect breaking changes between releases.
:::

## 1. Check the basics

A 64-bit Linux machine (x86_64 or arm64) with **systemd** and **Docker**. See [Requirements](/docs/requirements/).

## 2. Install

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh
```

The script downloads the latest release, verifies its SHA256 checksum and starts the `leviathan` service. Read [what it does](/docs/install-script/) before running it.

## 3. Create the Admiral

The first account is the owner of this install.

```sh
sudo -u leviathan leviathan user create <callsign> --config /etc/leviathan/config.toml
```

## 4. Open the dashboard

Browse to `http://<your-machine>:8080` and log in. To reach it from outside your network, see [Domain and ports](/docs/domain-and-ports/).
