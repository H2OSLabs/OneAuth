# OIDC Provider Registry

Compile-time set of OIDC provider types OneAuth supports. Two groups:

- **Native** — Kratos handles the OAuth flow directly using the provider type string (e.g. `google`, `microsoft`). We just declare the FieldSpec shape so the admin UI can render a form. 26 entries, each in `native_<type>.go`.
- **Custom** — OneAuth implements the OAuth flow ourselves via `CustomAdapter`. Currently 1 entry (`wechat`) in `internal/oidc/adapters/wechat/`.

## Adding a new native provider

A new provider lands in upstream Kratos roughly once per quarter. To add it here:

1. Read `https://github.com/ory/kratos/blob/<version>/selfservice/strategy/oidc/provider_<type>.go` upstream
2. Note: which fields are required, which are sensitive, any provider-specific extras (tenant, key_id, etc.)
3. Create `native_<type>.go` in this directory. Copy the closest existing file as template.
4. Add a default mapper jsonnet at `kratos/mappers/oidc.<type>.jsonnet` (start from `oidc.generic.jsonnet`).
5. Bump `KratosVersion` and `LastSyncedAt` on the new entry.
6. Run `go test ./internal/oidc/registry/...` — `TestNativeCount_AllTwentySixRegistered` may need a count bump.

## Kratos-upgrade sync (every Kratos minor release)

When OneAuth bumps Kratos version:

1. Diff `selfservice/strategy/oidc/provider_*.go` between old and new Kratos versions
2. For each removed provider: add a deprecation note to the registry entry's `Help` field; do NOT delete (existing DB rows would break)
3. For each added provider: follow "Adding a new native provider" above
4. For each existing provider: re-verify FieldSpec matches upstream's required fields; bump `KratosVersion` + `LastSyncedAt` on the entry even if no field change
5. Update `TestNativeCount_AllTwentySixRegistered` if the count changed

The UI surfaces `KratosVersion` + `LastSyncedAt` per type as a tooltip, so operators can see at a glance which entries are stale.

## Adding a new custom adapter

1. Create `internal/oidc/adapters/<type>/`
2. Implement `CustomAdapter` interface (`Type`, `RenderKratosConfig`, `SyncHydraClient`, `RegisterRoutes`)
3. In an `init()`, call `registry.Register(registry.TypeMeta{... Group: registry.GroupCustom, Adapter: &Adapter{}})`
4. Add a default mapper at `kratos/mappers/oidc.<type>.jsonnet`
5. The custom adapter is responsible for any Hydra OAuth client setup (`SyncHydraClient`) and OAuth handler routes (`RegisterRoutes`)

See `internal/oidc/adapters/wechat/` for the canonical example.
