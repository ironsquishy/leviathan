# Leviathan

**Host game servers for your friends from your own Linux machine.**

Leviathan is a self-hosted web dashboard for game servers. Install it on a
Linux box, open it in your browser, and start a Minecraft, Valheim or
Project Zomboid server in a couple of clicks. Invite your friends, give each
of them a rank, and they can start, stop, configure and mod the servers you
allow, without ever touching a terminal.

[![CI](https://github.com/ironsquishy/leviathan/actions/workflows/ci.yaml/badge.svg)](https://github.com/ironsquishy/leviathan/actions/workflows/ci.yaml)
[![License: PolyForm Noncommercial](https://img.shields.io/badge/license-PolyForm%20Noncommercial-blue)](LICENSE.md)
[![Sponsor](https://img.shields.io/badge/sponsor-ironsquishy-ea4aaa?logo=githubsponsors)](https://github.com/sponsors/ironsquishy)
[![Ko-fi](https://img.shields.io/badge/ko--fi-ironsquishy-ff5e5b?logo=kofi&logoColor=white)](https://ko-fi.com/ironsquishy)

> **Status: early, and in active development.** The server and the
> dashboard work, and they've been tested on a fresh Ubuntu machine, from
> install to a running Minecraft server. There is no packaged release yet;
> the first one (v0.1.0) is coming. Until then,
> [build it from source](#install-from-source).

## Why Leviathan

- **Your hardware, your rules.** No monthly hosting bill and no third party
  holding your worlds. Everything runs on a machine you own.

- **Friends can help run things.** Five ranks, from Admiral (the owner) down
  to Visitor, decide who can start servers, use the console, change
  settings or invite others.

- **Secure by default.** Logins need HTTPS, passwords are hashed with
  Argon2id, two-factor login is built in, and every action is written to an
  audit log.

- **Nothing to babysit.** Each game server runs in its own Docker container,
  so one crashing or misbehaving server can't take the others down.

## Features

- **Pods dashboard:** every server at a glance with its status, live CPU and
  memory, and one-click Start and Stop.

- **New server form:** pick a game and fill in its settings (world name,
  difficulty, player limit and so on). The form is built from the game's
  template, so new games get a form automatically.

- **Live console:** watch the server log as it happens and send commands
  (Minecraft via RCON).

- **Mods:** upload and remove mod files from the browser (Minecraft with
  Fabric, Forge or NeoForge; Valheim with BepInEx).

- **Performance history:** charts of the last 24 hours and 7 days for each
  server and for the machine.

- **Resource limits:** cap each server's memory and CPU, so a busy one
  can't slow the rest down.

- **Crew management:** invite friends with a one-time passphrase, change
  their rank, or reset their access.

- **Account security:** change your passphrase, and turn on two-factor login
  with any authenticator app, with recovery codes.

- **Audit log:** every login, server change, console command and rank
  change, with who, when and from where. Kept for 90 days.

- **Host stats:** live CPU, memory, disk and network gauges for the whole
  machine.

- **Bring your own games:** add any game that has a Docker image with a
  short YAML file. No rebuild needed.

## Supported games

| Game | Console commands | Mod uploads |
| --- | :-: | :-: |
| Minecraft (Java) | ✓ | ✓ |
| Valheim | | ✓ |
| Project Zomboid | | |

More games can be added with a template: see
[Adding a game](docs/CONFIGURATION.md#adding-a-game).

## Requirements

- A 64-bit Linux machine (amd64 or arm64) with systemd.

- [Docker Engine](https://docs.docker.com/engine/install/).

- Enough RAM for the games you want to run. Leviathan itself is small; a
  Minecraft server typically wants 2 to 4 GB.

## Install

Once the first release is out, installing is one command on your Linux
machine:

```bash
curl -fsSL https://raw.githubusercontent.com/ironsquishy/leviathan/main/install.sh | sudo sh
```

The script downloads the release, checks its SHA-256 checksum, creates a
`leviathan` system user, writes `/etc/leviathan/config.toml` and starts the
`leviathan` service. Run it again to upgrade; your config and data are
kept.

### Install from source

Until then, build the release archive yourself. On any computer with
[Go 1.27](https://go.dev/dl/), [Node.js](https://nodejs.org) 20.19+ or
22.12+, and `make`:

```bash
git clone https://github.com/ironsquishy/leviathan.git
cd leviathan
make dist
```

That builds the dashboard and the Linux binaries into `dist/`. Copy the
archive for your machine, `checksums.txt` and `install.sh` to the Linux
machine, then run the installer there:

```bash
sudo LEVIATHAN_ARCHIVE=./leviathan_linux_amd64.tar.gz sh install.sh
```

### Create your account

The first account becomes the **Admiral**, the owner:

```bash
sudo -u leviathan leviathan user create yourname
```

## Open the dashboard

Leviathan listens on `127.0.0.1:8080`, so only the machine itself can reach
it at first. Logins need HTTPS, which browsers only skip for `localhost`.
Pick whichever of these fits:

- **Just you, for now: an SSH tunnel.** From your own computer, run
  `ssh -L 8080:127.0.0.1:8080 you@your-machine` and open
  <http://localhost:8080>.

- **You and friends on a private network: Tailscale.** With
  [Tailscale](https://tailscale.com) on the machine,
  `sudo tailscale serve --bg 8080` gives the dashboard an HTTPS address that
  only people on your tailnet can open.

- **Anyone with the link: a reverse proxy and a domain.**
  [Caddy](https://caddyserver.com) gets a certificate automatically. Point
  your domain's DNS at the machine, open ports 80 and 443, then run:

  ```bash
  caddy reverse-proxy --from games.example.com --to 127.0.0.1:8080
  ```

  If the proxy runs on another machine, see
  [Trusted proxies](docs/CONFIGURATION.md#trusted-proxies).

### Let friends join your games

The dashboard and the games are separate. Players connect straight to the
game's port, for example `your-machine:25565` for Minecraft. On your home
network that just works (allow the port if the machine has a firewall,
such as `sudo ufw allow 25565/tcp`). For friends outside your network,
forward the game's port on your router, or have them join your tailnet.

## Ranks

Invite friends from the Crew page and give each a rank:

| Permission | Admiral | Captain | Operator | Crew | Visitor |
| --- | :-: | :-: | :-: | :-: | :-: |
| View servers, logs and stats | ✓ | ✓ | ✓ | ✓ | ✓ |
| Start and stop | ✓ | ✓ | ✓ | ✓ | |
| Console commands | ✓ | ✓ | ✓ | | |
| Change settings and limits | ✓ | ✓ | | | |
| Upload and delete mods | ✓ | ✓ | | | |
| View crew | ✓ | ✓ | ✓ | | |
| Change ranks | ✓ | ✓ | | | |
| See host stats | ✓ | ✓ | ✓ | | |
| Read the audit log | ✓ | ✓ | | | |
| Create and delete servers | ✓ | | | | |

There is exactly one Admiral. You can only manage accounts ranked below
your own, and nobody changes their own rank. Ownership moves only on the
machine, with `leviathan user role <name> ADMIRAL`.

## On the machine

```bash
systemctl status leviathan          # is it running?
journalctl -u leviathan -f          # follow its log
sudo systemctl restart leviathan

leviathan update --check            # is there a newer release?
sudo leviathan update               # download, verify, replace, restart

sudo leviathan uninstall            # remove the program, keep your data
sudo leviathan uninstall --purge    # also delete every server, save and account
```

Uninstall lists what it will remove and asks you to type `yes` first.

Accounts can also be managed from the command line, which is how you fix a
forgotten Admiral passphrase:

```bash
sudo -u leviathan leviathan user create bob --role CREW
sudo -u leviathan leviathan user role bob OPERATOR
sudo -u leviathan leviathan user passphrase bob   # new passphrase, logs bob out
sudo -u leviathan leviathan user reset-2fa bob    # turns off bob's two-factor login
```

## Try it locally with Docker

To look around without installing anything on a server, run Leviathan in a
container on your own computer. You need Docker, plus Node.js to build the
dashboard first.

```bash
git clone https://github.com/ironsquishy/leviathan.git
cd leviathan
make ui-install ui
docker compose up --build -d
docker compose exec leviathan leviathan user create admin
```

Then open <http://localhost:8080>. Game servers start next to it in your
Docker, and data is kept in `./data`. `docker compose down` stops Leviathan
(game servers keep running).

This setup runs in dev mode and gives the container control of your
Docker, so use it for local testing only.

## Documentation

- [Configuration](docs/CONFIGURATION.md): settings, the data folder,
  reverse proxies, and adding your own games.

- [Using the API](docs/API.md): everything the dashboard does goes through a
  GraphQL API, so you can script Leviathan too.

## Development

You need Go 1.27, Node.js and Docker.

```bash
make dev      # Go API and the Vite dashboard together, on http://localhost:5173
make up       # the same, in Docker, reloading on save
make check    # formatting, vet, tests, lint and build
make dist     # release archives in dist/
```

After editing a `.graphqls` schema, run `go generate ./...`. Commits follow
[Conventional Commits](https://www.conventionalcommits.org) (`feat:`,
`fix:`, `docs:` and so on). Pushing a `v*` tag builds a GitHub release with
GoReleaser.

## Contributing

Bug reports, ideas and code are welcome: see
[CONTRIBUTING.md](CONTRIBUTING.md).

## Support the project

Leviathan is free for noncommercial use. If it's useful to you, you can
[sponsor its development](https://github.com/sponsors/ironsquishy) on GitHub,
or [leave a tip on Ko-fi](https://ko-fi.com/ironsquishy).

## Security

Found a security problem? Please don't open a public issue. Report it
privately from this repository's **Security** tab, using **Report a
vulnerability**.

## License

Leviathan is free for personal and other noncommercial use under the
[PolyForm Noncommercial License 1.0.0](LICENSE.md). Selling it, or selling
a service built on it, is not allowed.
