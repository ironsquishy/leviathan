# Leviathan

A self-hosted dashboard for running game servers with friends. Leviathan
runs on a Linux machine, starts each game server in its own Docker
container, and lets the people you invite start, stop, configure and mod
them, each with only the permissions you give them.

> **Status:** the server and its GraphQL API are done; the web dashboard is
> being built next. Until then you use Leviathan through the GraphQL
> playground or `curl`.

## Features

- **Games:** Minecraft (Java), Valheim and Project Zomboid built in. Add
  more with a YAML file, no rebuild needed.
- **One container per server:** saves live in Docker volumes and survive
  updates, setting changes and restarts.
- **Settings:** each game's settings are typed (text, number, yes/no, list),
  checked, and applied by recreating the container.
- **Live console:** stream logs and send commands (Minecraft via RCON).
- **Mods:** upload and delete mod files per server (Minecraft, Valheim).
- **Roles:** five roles, from Admiral (owner) to Visitor.
- **Secure login:** Argon2id passwords, optional two-factor login, HttpOnly
  session cookies, rate limiting.
- **Audit log:** every login, server change, console command and role
  change, with who, when and from which IP. Kept 90 days.
- **Host stats:** live CPU, memory, disk and network use of the machine, for
  Operators and up.
- **Server stats:** live CPU, memory, network and disk use of each game
  server, for everyone.
- **Resource limits:** cap the memory and CPU of each server, so a busy one
  can't slow down the others.
- **Performance history:** charts of the last 24 hours and 7 days, for the
  machine and each game server.
- **One-line install:** a single static binary plus a systemd service.

## Install

You need a Linux machine (amd64 or arm64) with systemd and
[Docker](https://docs.docker.com/engine/install/).

```bash
curl -fsSL https://raw.githubusercontent.com/ironsquishy/leviathan/main/install.sh | sudo sh
```

The script downloads the latest release, checks its SHA-256 checksum,
creates a `leviathan` system user, writes `/etc/leviathan/config.toml` and
starts the `leviathan` service. Run it again to upgrade; your config and
data are kept. To install a specific version:

```bash
curl -fsSL https://raw.githubusercontent.com/ironsquishy/leviathan/main/install.sh | sudo LEVIATHAN_VERSION=v0.1.0 sh
```

### Create the first account

The first account becomes the **Admiral** (owner):

```bash
sudo -u leviathan leviathan user create alice
```

### Make it reachable over HTTPS

Leviathan listens on `127.0.0.1:8080` only, and logins require HTTPS. Put a
reverse proxy in front. [Caddy](https://caddyserver.com) gets a certificate
automatically:

```bash
caddy reverse-proxy --from games.example.com --to 127.0.0.1:8080
```

Point the domain's DNS at the machine and open ports 80 and 443, plus each
game's port (for example 25565/tcp for Minecraft).

A proxy on the same machine needs no further setup. If yours runs elsewhere,
see [Trusted proxies](#trusted-proxies).

### Manage the service

```bash
systemctl status leviathan
journalctl -u leviathan -f
sudo systemctl restart leviathan
```

### Update

```bash
leviathan update --check      # is there a newer release?
sudo leviathan update         # download, verify, replace, restart
sudo leviathan update --version v0.1.0   # a specific release (also downgrades)
```

Config, accounts and game servers are kept. Running `install.sh` again
does the same.

### Uninstall

```bash
sudo leviathan uninstall            # remove the program and service, keep data
sudo leviathan uninstall --purge    # also delete every game server, save, mod,
                                    # account and the config
```

It lists what it will remove and asks you to type `yes` first (skip with
`--yes`). With `--purge`, game servers are removed from Docker before any
files, so if Docker is down nothing is deleted and you can retry.

## Try it locally with Docker

No install needed, just Docker. This runs Leviathan in a container that
controls your machine's Docker, so game servers start next to it.

```bash
git clone https://github.com/ironsquishy/leviathan.git
cd leviathan
docker compose up --build -d
docker compose exec leviathan leviathan user create admin
```

Then open <http://localhost:8080/graphql> for the playground (see
[Using the API](#using-the-api)). Data is kept in `./data`.

```bash
docker compose logs -f     # Leviathan's logs
docker compose down        # stop Leviathan (game servers keep running)
```

Notes:

- The compose file runs `serve --dev`, so it's for local testing only.
- Mounting the Docker socket gives the container root-level control of
  your machine.
- Run `docker compose` from the repo folder: `./data` must have the same
  path inside and outside the container, so mods folders mount correctly.

## Accounts and roles

```bash
leviathan user create bob                  # prompts for a password; role VISITOR
leviathan user create carol --role CREW
leviathan user role bob OPERATOR
leviathan user role carol ADMIRAL          # hands ownership to carol
leviathan user passphrase carol            # new passphrase, logs carol out everywhere
leviathan user reset-2fa carol             # turns off carol's two-factor login
```

On an installed machine, prefix these with `sudo -u leviathan`.

| Permission | Admiral | Captain | Operator | Crew | Visitor |
| --- | :-: | :-: | :-: | :-: | :-: |
| View servers, logs and stats | ✓ | ✓ | ✓ | ✓ | ✓ |
| Start and stop | ✓ | ✓ | ✓ | ✓ | |
| Console commands | ✓ | ✓ | ✓ | | |
| Change settings and limits | ✓ | ✓ | | | |
| Upload and delete mods | ✓ | ✓ | | | |
| View users | ✓ | ✓ | ✓ | | |
| Change user roles | ✓ | ✓ | | | |
| See host stats | ✓ | ✓ | ✓ | | |
| Read the audit log | ✓ | ✓ | | | |
| Create and delete servers | ✓ | | | | |

There is exactly one Admiral. Ownership moves only with
`leviathan user role <name> ADMIRAL`.

In the dashboard you can only add, change, reset or delete accounts whose
role is below yours: the Admiral manages Captains and down, a Captain
manages Operators and down. Nobody changes their own role, and the
Admiral's account is changed only on the machine, so a forgotten Admiral
passphrase is fixed with `leviathan user passphrase`.

## Using the API

Leviathan's API is GraphQL at `/graphql`. With `serve --dev` (and the
Docker setup above) a playground runs at the same address in the browser:
log in first with `POST /api/login`, then try:

```graphql
# What can I host?
{ games { key name hasConsole hasMods settings { key label type default options } } }

# Create a Minecraft server (Admiral only). The EULA must be accepted.
mutation {
  createServer(input: {
    name: "survival"
    game: "minecraft"
    settings: [{ key: "eula", value: "true" }, { key: "difficulty", value: "hard" }]
  }) { id name status }
}

# Start it, and check on everything
mutation { startServer(id: "1") { status } }
{ servers { id name game status ports { hostPort protocol } } }

# Change a setting (the container is recreated, saves are kept)
mutation { updateServerSettings(id: "1", settings: [{ key: "max_players", value: "20" }]) { status } }

# Console
mutation { sendCommand(id: "1", command: "list") }
subscription { serverLogs(id: "1", tail: 50) }
```

With `curl`:

```bash
curl -c cookies -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"your password"}' http://localhost:8080/api/login

curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ servers { id name status } }"}' http://localhost:8080/graphql
```

### Mods

```bash
# Upload (Admiral or Captain). The game loads it at the next start.
curl -b cookies -F file=@sodium.jar http://localhost:8080/api/servers/1/mods
```

List and delete with GraphQL: `{ mods(serverId: "1") { name size } }` and
`mutation { deleteMod(serverId: "1", name: "sodium.jar") }`. Minecraft needs
Server type set to Fabric, Forge or NeoForge; Valheim needs BepInEx turned on.

### Accounts

```bash
# Add a friend. The reply has a one-time passphrase to send them.
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"mutation { createUser(username: \"bob\", role: CREW) { user { id } passphrase } }"}' \
  http://localhost:8080/graphql
```

`resetPassphrase(id: "3")` gives a new one-time passphrase and logs them
out; `deleteUser(id: "3")` removes the account (their servers stay).
Everyone can change their own with
`changePassphrase(current: "...", newPassphrase: "...")`, which logs out
every session, so log in again afterwards.

### Two-factor login

Optional. Each user turns it on for their own account, and login then asks
for a code from their authenticator app:

1. `beginTwoFactor(passphrase: "...") { uri secret }`: show `uri` as a QR
   code to scan, or type `secret` into an authenticator app.
2. `confirmTwoFactor(code: "123456")`: returns ten recovery codes, shown
   once. Keep them somewhere safe.

`twoFactor { enabled recoveryCodesLeft }` shows the status, and
`disableTwoFactor(passphrase: "...", code: "...")` turns it off with a code
from the app or a recovery code.

`POST /api/login` answers `401` with `"twoFactorRequired": true` when the
password is right but a code is needed. Send the same request again with
`"code": "123456"` added. A recovery code works there too, once.

Lost the phone and the recovery codes? On the server, run
`leviathan user reset-2fa <name>`.

### Audit log

```bash
# The 50 newest events (Admiral or Captain)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ auditLog { id at actor action target detail ip } }"}' http://localhost:8080/graphql
```

Filter with `action: "auth.login_failed"` or `actor: "bob"`, and page with
`before: "<id of the last event>"`. `auditActions` lists every action name.
Behind a reverse proxy, see [Trusted proxies](#trusted-proxies) if every IP is
the same.

### Host stats

```bash
# How busy the machine is (Operator and up)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ hostStats { cpuPercent memoryUsed memoryTotal diskFree } }"}' http://localhost:8080/graphql
```

Measured every 5 seconds. `hostHistory` returns the last hour, and the
`hostStats` subscription sends each new sample. Sizes are in bytes, network
in bytes per second. The disk is the one that holds the data folder; Docker
may keep game data on another one.

### Server stats

```graphql
# What one running server uses, about once a second (every role)
subscription { serverStats(id: "1") { cpuCores memoryUsed networkSent diskWritten } }
```

`cpuCores` counts busy cores: 1.5 means one and a half. The stream ends
when the server stops.

### Resource limits

```bash
# At most 4 GB of memory and two CPU cores (Admiral and Captain)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"mutation { updateServerLimits(id: \"1\", limits: { memoryMB: 4096, cpuCores: 2 }) { limits { memoryMB cpuCores } } }"}' http://localhost:8080/graphql
```

`createServer` takes `limits` too. Without them a server may use the whole
machine. A running server restarts to apply new limits. The mutation sets
both limits, and leaving one out removes it.

- **CPU:** a game that wants more than its limit runs slower.
- **Memory:** a game that goes over its limit is killed and restarted, without
  saving. So the limit must be at least 512 MB above the game's own memory
  setting (Minecraft and Zomboid have one). Mods may need more.

### Performance history

```bash
# The last 24 hours of one server (every role)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ serverChart(id: \"1\", range: DAY) { at cpuCores cpuPeak memoryUsed } }"}' http://localhost:8080/graphql
```

`hostChart` does the same for the machine (Operator and up). `DAY` has one
point per 5 minutes, `WEEK` one per 30 minutes. A gap means the server was
stopped. Leviathan saves one row per minute for the machine and each running
server, and deletes them after 7 days: about 4 MB with 5 servers.

## Configuration

Settings come from defaults, then the config file, then environment
variables, then flags (each overrides the one before).

| Setting | Config file | Environment | Default |
| --- | --- | --- | --- |
| Listen address | `addr` | `LEVIATHAN_ADDR` | `:8080` (installer: `127.0.0.1:8080`) |
| Data folder | `data_dir` | `LEVIATHAN_DATA_DIR` | `./data` (installer: `/var/lib/leviathan`) |
| Trusted proxies | `trusted_proxies` | `LEVIATHAN_TRUSTED_PROXIES` (commas between) | `127.0.0.1`, `::1` |
| Config file | | `LEVIATHAN_CONFIG` | `/etc/leviathan/config.toml` |

```toml
# /etc/leviathan/config.toml
addr = "127.0.0.1:8080"
data_dir = "/var/lib/leviathan"
trusted_proxies = ["127.0.0.1", "::1"]
```

Inside the data folder: `leviathan.db` (accounts, servers, settings),
`secret.key` (encrypts two-factor secrets; back it up with the database),
`mods/<server>/` (mod files) and `games/` (extra game templates).

### Trusted proxies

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
[`internal/games/templates/`](internal/games/templates) are full examples.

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

## Development

You need Go 1.27 and Docker.

```bash
make run ARGS="serve --dev"   # run from source
make check                    # vet, test, build
make build-linux              # cross-compile for Linux servers
go generate ./...             # after editing a .graphqls schema
```

Commits follow [Conventional Commits](https://www.conventionalcommits.org)
(`feat:`, `fix:`, `docs:` and so on).

### Releases

Push a version tag and GitHub Actions builds the Linux binaries with
GoReleaser and publishes them as a GitHub release:

```bash
git tag v0.1.0 && git push origin v0.1.0
```

## License

Leviathan is free for personal and other noncommercial use under the
[PolyForm Noncommercial License 1.0.0](LICENSE.md). Selling it, or selling
a service built on it, is not allowed.