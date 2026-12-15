---
title: Update and uninstall
description: Keep Leviathan current, reinstall it, or remove it.
---

The installer handles the whole lifecycle. Pass a command after `sh -s --`.

## Update

Replaces the binary with the latest release and restarts the service. Config and data are kept.

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh -s -- update
```

## Reinstall

Same as update. Use it to repair a broken binary or unit file.

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh -s -- reinstall
```

## Uninstall

Removes the binary and the service. Keeps `/etc/leviathan` and `/var/lib/leviathan`.

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh -s -- uninstall
```

## Purge

:::danger
This deletes your config, database and game data. It cannot be undone.
:::

```sh
curl -fsSL https://github.com/ironsquishy/leviathan/releases/latest/download/install.sh | sh -s -- uninstall --purge
```

Game containers stay in Docker. Remove them with `docker ps -a` and `docker rm`.
