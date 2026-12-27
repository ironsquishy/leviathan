# Using the API

Leviathan's API is GraphQL at `/graphql`. With `serve --dev` (and the
[Docker setup](../README.md#try-it-locally-with-docker)) a playground runs at the same address in the browser:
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

## Mods

```bash
# Upload (Admiral or Captain). The game loads it at the next start.
curl -b cookies -F file=@sodium.jar http://localhost:8080/api/servers/1/mods
```

List and delete with GraphQL: `{ mods(serverId: "1") { name size } }` and
`mutation { deleteMod(serverId: "1", name: "sodium.jar") }`. Minecraft needs
Server type set to Fabric, Forge or NeoForge; Valheim needs BepInEx turned on.

## Accounts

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

## Two-factor login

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

## Audit log

```bash
# The 50 newest events (Admiral or Captain)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ auditLog { id at actor action target detail ip } }"}' http://localhost:8080/graphql
```

Filter with `action: "auth.login_failed"` or `actor: "bob"`, and page with
`before: "<id of the last event>"`. `auditActions` lists every action name.
Behind a reverse proxy, see [Trusted proxies](CONFIGURATION.md#trusted-proxies) if every IP is
the same.

## Host stats

```bash
# How busy the machine is (Operator and up)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ hostStats { cpuPercent memoryUsed memoryTotal diskFree } }"}' http://localhost:8080/graphql
```

Measured every 5 seconds. `hostHistory` returns the last hour, and the
`hostStats` subscription sends each new sample. Sizes are in bytes, network
in bytes per second. The disk is the one that holds the data folder; Docker
may keep game data on another one.

## Server stats

```graphql
# What one running server uses, about once a second (every role)
subscription { serverStats(id: "1") { cpuCores memoryUsed networkSent diskWritten } }
```

`cpuCores` counts busy cores: 1.5 means one and a half. The stream ends
when the server stops.

## Resource limits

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

## Performance history

```bash
# The last 24 hours of one server (every role)
curl -b cookies -H 'Content-Type: application/json' \
  -d '{"query":"{ serverChart(id: \"1\", range: DAY) { at cpuCores cpuPeak memoryUsed } }"}' http://localhost:8080/graphql
```

`hostChart` does the same for the machine (Operator and up). `DAY` has one
point per 5 minutes, `WEEK` one per 30 minutes. A gap means the server was
stopped. Leviathan saves one row per minute for the machine and each running
server, and deletes them after 7 days: about 4 MB with 5 servers.
