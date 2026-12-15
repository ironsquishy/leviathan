# Leviathan site

Landing page + docs (Astro + Starlight). Deployed to AWS S3 + CloudFront by `.github/workflows/site.yml`; infra in `../infra/aws`.

```sh
npm ci
npm run dev     # http://localhost:4321
npm run build   # static output in dist/
```

- Landing page: `src/pages/index.astro`
- Docs: `src/content/docs/docs/*.md` (sidebar in `astro.config.mjs`)
- Theme: `src/styles/theme.css`
- `public/install.sh` is copied from `../scripts/install.sh` on every build. Edit the original.
- Domain: set `SITE_URL` (placeholder `https://leviathan.example`).
