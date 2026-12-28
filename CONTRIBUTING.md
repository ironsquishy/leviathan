# Contributing

Thanks for helping out. Bug reports, ideas, documentation and code are all
welcome.

## Bugs and ideas

[Open an issue](https://github.com/ironsquishy/leviathan/issues). For a bug,
please include:

- what you did, what you expected, and what happened instead

- the output of `leviathan version`, and your Linux distribution

- the lines around the problem from `journalctl -u leviathan`, with anything
  private removed

Found a security problem? Don't open an issue. See
[Security](README.md#security).

## Code

For anything bigger than a small fix, open an issue first, so we can agree
on the approach before you spend time on it.

1. Fork the repository and create a branch.

2. Install Go 1.27, Node.js 20.19+ or 22.12+, and Docker, then run
   `make ui-install`.

3. Run `make dev` and open <http://localhost:5173>.

4. Make your change, with a test if it changes how the Go code behaves.

5. Run `make check`. It covers formatting, vet, tests, lint and the build.

6. Open a pull request that says what changed and why. Commits follow
   [Conventional Commits](https://www.conventionalcommits.org), such as
   `fix: keep the console open after a restart`.

After editing a `.graphqls` schema, run `go generate ./...` and
`npm --prefix ui run codegen`, and commit the generated files.

To support another game you often don't need any Go: see
[Adding a game](docs/CONFIGURATION.md#adding-a-game).

## License

Leviathan uses the [PolyForm Noncommercial License 1.0.0](LICENSE.md), which
is source-available: noncommercial use is free, and selling it isn't allowed.
