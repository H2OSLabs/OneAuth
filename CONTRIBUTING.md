# Contributing to OneAuth

## Development

- Use Go 1.21 or newer.
- Use Node.js 18 or newer for the web application.
- Run `go test ./...` and `npm --prefix web run build` before opening a pull
  request when those toolchains are available.
- Keep examples and documentation free of real credentials, tokens, personal
  data, and private deployment exports.

## Security

Do not commit `.env` files, OIDC client secrets, Hydra/Kratos admin tokens,
SMTP passwords, user exports, Cloudflare Wrangler cache files, private keys, or
production deployment bundles.

## Pull Requests

- Keep changes focused and explain the authentication behavior affected.
- Include tests for login, token, RBAC, or admin API behavior changes.
- Update documentation when configuration or deployment behavior changes.
