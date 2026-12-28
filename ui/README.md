# Leviathan dashboard

The web dashboard for [Leviathan](../README.md), built with React, TypeScript
and Vite. `npm run build` writes to `../web/dist`, and the Go binary embeds
it from there.

## Develop

From the repository root, `make ui-install` once, then `make dev`. That runs
the Go API and Vite together on <http://localhost:5173>.

In this folder:

```bash
npm run fix       # format and fix lint problems
npm run check     # formatting, lint and types
npm run build     # production build into ../web/dist
npm run codegen   # regenerate src/api/gql after a query or schema change
```

## Layout

| Folder           | What's in it                                           |
| ---------------- | ------------------------------------------------------ |
| `src/api`        | GraphQL queries, the Apollo client and generated types |
| `src/hooks`      | Data and actions for the screens                       |
| `src/lib`        | Plain helpers                                          |
| `src/components` | Shared pieces, such as panels, buttons and gauges      |
| `src/screens`    | One folder per page                                    |
| `src/styles`     | Theme tokens and global styles                         |

`src/api`, `src/hooks` and `src/lib` stay free of browser page code where
possible, so another client could reuse them.
