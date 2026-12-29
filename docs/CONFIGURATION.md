# Configuration

Settings come from defaults, then the config file, then environment
variables, then flags (each overrides the one before).

| Setting | Config file | Environment | Default |
| --- | --- | --- | --- |
| Listen address | `addr` | `LEVIATHAN_ADDR` | `:8080` (installer: `127.0.0.1:8080`) |
| Data folder | `data_dir` | `LEVIATHAN_DATA_DIR` | `./data` (installer: `/var/lib/leviathan`) |
| Trusted proxies | `trusted_proxies` | `LEVIATHAN_TRUSTED_PROXIES` (commas between) | `127.0.0.1`, `::1` |
| Public address | `public_address` | `LEVIATHAN_PUBLIC_ADDRESS` | none (the dashboard's own address) |
| Config file | | `LEVIATHAN_CONFIG` | `/etc/leviathan/config.toml` |

```toml
# /etc/leviathan/config.toml
addr = "127.0.0.1:8080"
data_dir = "/var/lib/leviathan"
trusted_proxies = ["127.0.0.1", "::1"]
public_address = "games.example.com"
```

Inside the data folder: `leviathan.db` (accounts, servers, settings),
`secret.key` (encrypts two-factor secrets; back it up with the database),
`mods/<server>/` (mod files) and `games/` (extra game templates).

## Trusted proxies

Behind a reverse proxy, every request comes from the proxy's address. The
proxy passes on the visitor's real one in the `X-Forwarded-For` header, and
Leviathan uses it for the login limits and the audit log. Anyone can fake
that header, so it only counts when it comes from an address in
`trusted_proxies`.

- **Proxy on the same machine:** nothing to set.
- **Proxy on another machine or in a container:** add its address, or a range
  such as `172.18.0.0/16`. Also set `addr` so the proxy can reach Leviathan,
  and let only the proxy reach that port: this part isn't encrypted.
- **nginx:** it passes on a visitor's own, possibly fake, header unless you
  add this line. Caddy does the right thing by itself.

```nginx
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
```

An empty list (`trusted_proxies = []`) ignores the header.

## Adding a game

Drop a YAML file in `<data folder>/games/` and restart Leviathan. It's
checked at startup; a mistake stops startup with the file name and line.
The built-in templates in
[`internal/games/templates/`](../internal/games/templates) are full examples.

```yaml
key: terraria                      # 1-32 lowercase letters, digits, dashes
name: Terraria
image: example/terraria-server     # any Docker image
ports:
  - {host_port: 7777, container_port: 7777, protocol: tcp}
volumes: [/data]                   # folders that hold saves
settings:
  - key: world
    label: World name
    type: STRING                   # STRING, INT, BOOL or ENUM
    default: Leviathan
    env: WORLD                     # environment variable the image reads
```
