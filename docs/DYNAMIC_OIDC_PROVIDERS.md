# Dynamic OIDC Provider Configuration

OneAuth manages Google / GitHub / WeChat OIDC provider credentials in its database, encrypted with a Key Encryption Key (KEK). Admins can update credentials through the admin UI without restarting Kratos.

## One-time setup (per environment)

1. Generate a 32-byte KEK and add it to your env:

   ```
   ONEAUTH_PROVIDER_KEK=$(openssl rand -base64 32)
   ```

   **Critical:** store the KEK separately from your DB backups. Loss of the KEK means all stored secrets become unrecoverable. Compromise of *both* KEK and DB equals compromise of all third-party credentials.

2. Add template/output paths matching your environment:

   ```
   ONEAUTH_KRATOS_TEMPLATE_PATH=/etc/config/kratos/kratos.yml.tmpl
   ONEAUTH_KRATOS_CONFIG_PATH=/etc/config/kratos/kratos.yml
   ```

3. Convert your existing `kratos.yml` to a template by replacing the `selfservice.methods.oidc.config.providers` block with a single line `# ONEAUTH:OIDC_PROVIDERS` (preserve indentation). Save as `kratos.yml.tmpl`.

## First boot

On startup, OneAuth's bootstrap seeder runs **only if the `oidc_providers` table is empty**, in this priority order:

1. **YAML extract:** parse the file at `ONEAUTH_KRATOS_CONFIG_PATH` and pull plaintext credentials for any provider whose values are real (not `OVERRIDDEN-BY-ENV` and not empty).
2. **`ONEAUTH_SEED_*` env vars:** for any provider not seeded in step 1, check `ONEAUTH_SEED_<UPPER_ID>_CLIENT_ID` / `_CLIENT_SECRET`.
3. **Legacy WeChat env:** for the `wechat` provider only, also accept the existing `WECHAT_APP_ID` / `WECHAT_APP_SECRET`.

After seeding, the renderer overwrites `ONEAUTH_KRATOS_CONFIG_PATH` with the rendered output. Kratos's `watcherx` reloads the config automatically.

## Day-to-day usage

Sign in to the admin UI and visit "第三方登录" (`/admin/providers`). Three cards render — Google, GitHub, WeChat. Each card supports:

- **Edit:** change client_id and/or client_secret (leave secret empty to keep current value)
- **Switch:** flip enabled / disabled
- **Re-set on decryption failure:** if the card shows "密钥损坏" in red, click 编辑 and paste a fresh secret

All actions write to the audit log (`provider.update`, `provider.toggle`, `provider.secret_set`) and trigger an immediate re-render of `kratos.yml`.

## Failure modes

| Failure | Symptom | Fix |
|---|---|---|
| KEK env missing or wrong format | OneAuth refuses to start with explicit error | Set `ONEAUTH_PROVIDER_KEK` to a base64-encoded 32-byte value |
| KEK rotated, old ciphertext unreadable | Provider card shows "密钥损坏"; provider missing from rendered YAML | Click 编辑 on each affected provider and re-enter the secret |
| Template file missing | API returns 500 with explicit path in log | Set `ONEAUTH_KRATOS_TEMPLATE_PATH` correctly and ensure the file exists |
| YAML write fails (disk full, permissions) | API returns 500; DB transaction rolled back | Free disk / fix permissions on the kratos config directory |
| Bootstrap finds no source for a provider | That provider's card shows "未配置"; social login disabled for it | Click 配置 in the UI and paste credentials |

## Limitations

- **No KEK rotation tooling yet.** Rotating the KEK requires re-encrypting all rows under a new key during a maintenance window. A future tool will automate this.
- **Adding new provider types (Apple, LINE, Microsoft, etc.) requires a code change.** A+ scope only manages the three existing types.
- **Editing scopes, mapper jsonnet, or issuer URLs is not supported via UI.** These are hard-coded in `internal/oidc/renderer/renderer.go` (the `catalog` map). Edit and redeploy if you need to change them.
- **The on-disk `kratos.yml` files become generated content** after the first deploy — hand-edits to the providers section will be overwritten on next render. Edit the `.tmpl` instead for non-provider sections.

---

## M2 — Adding new providers via UI

As of M2, the admin UI supports adding any of the 26 Kratos-native OIDC provider types plus our self-implemented WeChat adapter. The Providers page now starts empty on a fresh deploy and grows as you add providers; previous "always 3 slots" behavior is gone.

### How to add a provider

1. Navigate to `/admin/providers`
2. Click "新增"
3. Pick a provider type from the dropdown:
   - **原生支持** group: Kratos handles the OAuth flow. Hover the info icon for the Kratos version this entry was last verified against.
   - **自实现** group: OneAuth bridges the OAuth flow ourselves (currently only `wechat`).
4. Pick a unique provider ID:
   - Default instance: use the type name itself (e.g. `google`)
   - Multi-instance: use type-suffix (e.g. `google-corp`, `google-personal`)
   - Format: lowercase letters + digits + hyphens, 2-64 chars
5. Fill the dynamic form (varies by provider type — Apple needs Team ID + Key ID + .p8 contents, Microsoft needs tenant, Generic OIDC needs issuer URL, etc.)
6. Submit. The provider is encrypted-at-rest and rendered into kratos.yml; Kratos auto-reloads.

### How to delete a provider

Click the red trash icon on a provider card and confirm. Hard delete (no soft-delete / undo). Audit log captures the event.

### Sensitive fields

Each provider type defines which fields are sensitive (FieldSpec.Sensitive=true). Apple's `private_key` (.p8 contents), all `client_secret` values, etc. are KEK-encrypted in the `config_json` JSONB column with the literal `ENC:` prefix.

API responses always mask these as `****<last4>`. Edit form leaves the secret field empty as a placeholder; submitting empty preserves the existing value.

### Custom adapter — WeChat

WeChat is the only entry in the "自实现" group as of M2. It bridges to standard OIDC via Hydra:

- The provider config in DB stores `client_id` (WeChat AppID) + `client_secret` (App Secret) + `redirect_url`
- The adapter renders `provider: generic, issuer_url: <hydra>` into kratos.yml
- Hydra OAuth client matching the wechat ID is provisioned on create (or via `scripts/create-hydra-wechat-client.sh` for pre-existing manual setups)

### Adding a NEW custom adapter

Beyond the 26 native types, you can add new OAuth-bridge providers like LINE / DingTalk / Lark by writing a Go adapter. See `internal/oidc/registry/README.md` for the procedure.

### Migration from M1

On startup, OneAuth runs `LegacySecretMigration`: any row with non-empty `client_secret_encrypted` (M1 storage) is migrated into `config_json["client_secret"]` with the `ENC:` prefix. Idempotent — safe to run repeatedly. Existing M1 deployments need no manual operator action.

The legacy `client_secret_encrypted` column is preserved for one release cycle; migration v4 will drop it.
