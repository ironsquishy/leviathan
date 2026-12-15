---
title: Domain and ports
description: Put your Leviathan dashboard on the public internet.
---

:::note[Work in progress]
Built-in HTTPS is planned. Until then, put a reverse proxy such as Caddy in front of Leviathan.
:::

## 1. Get a name

Use a domain you own, or a free dynamic DNS name if your home IP changes. Point an `A` record at your public IP.

## 2. Forward ports

On your router, forward these to the Leviathan host:

| Port | For |
| --- | --- |
| `443/tcp` | Dashboard over HTTPS (via the proxy) |
| `80/tcp` | HTTPS certificate issuance |
| Game ports | Each game's own ports, e.g. `25565/tcp` for Minecraft |

Do **not** forward `8080` directly. Keep the dashboard behind HTTPS.

## 3. HTTPS with Caddy

Caddy gets and renews a Let's Encrypt certificate automatically.

```caddy
dash.example.com {
	reverse_proxy 127.0.0.1:8080
}
```

Then bind Leviathan to localhost only in `/etc/leviathan/config.toml`:

```toml
addr = "127.0.0.1:8080"
```
