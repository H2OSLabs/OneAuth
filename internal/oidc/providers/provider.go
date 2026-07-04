// Package providers manages persistence of OIDC provider configuration.
// Sensitive values inside config_json are stored with the "ENC:<base64>"
// prefix (see internal/oidc/crypto). This package is unaware of which fields
// are sensitive — that lives in the registry's FieldSpec definitions.
package providers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// KnownIDs is the fixed set of provider slots supported in the A+ scope.
// Deprecated: Task 17 removes this once the Type Registry is fully wired.
var KnownIDs = []string{"github", "google", "wechat"}

// IsKnownID reports whether id is in the supported provider set.
// Deprecated: Task 17 removes this once the Type Registry is fully wired.
func IsKnownID(id string) bool {
	for _, k := range KnownIDs {
		if k == id {
			return true
		}
	}
	return false
}

// ErrNotFound is returned by Get/Delete when no row exists for the requested id.
var ErrNotFound = errors.New("oidc provider not found")

// Provider is the persisted state of a single OIDC provider.
//
// Type identifies which TypeMeta in the registry applies (and therefore which
// FieldSpec governs config_json). ConfigJSON is the raw JSONB bytes — callers
// pair it with a TypeMeta to decode/encode/validate.
type Provider struct {
	ID         string
	Type       string
	Label      string
	ClientID   string
	ConfigJSON []byte // raw JSONB; see registry/FieldSpec for schema
	Enabled    bool
	UpdatedAt  time.Time
	UpdatedBy  string

	// Deprecated: M1-era column. Repo Get/List don't populate it (Scan list does
	// not include it); kept on the struct so M1 callers in renderer/admin compile
	// during the staged refactor (T11 + T16 migrate to config_json["client_secret"]).
	// The DB column itself is preserved until migration v4 for rollback safety.
	ClientSecretEncrypted []byte
}

// Repo persists Provider rows.
type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) Upsert(ctx context.Context, p Provider) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO oidc_providers (id, type, label, client_id, config_json, enabled, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), $7)
		ON CONFLICT (id) DO UPDATE SET
			type = EXCLUDED.type,
			label = EXCLUDED.label,
			client_id = EXCLUDED.client_id,
			config_json = EXCLUDED.config_json,
			enabled = EXCLUDED.enabled,
			updated_at = NOW(),
			updated_by = EXCLUDED.updated_by
	`, p.ID, p.Type, sql.NullString{String: p.Label, Valid: p.Label != ""}, p.ClientID, p.ConfigJSON, p.Enabled, p.UpdatedBy)
	if err != nil {
		return fmt.Errorf("oidc provider upsert: %w", err)
	}
	return nil
}

func (r *Repo) Get(ctx context.Context, id string) (Provider, error) {
	var p Provider
	var label sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, type, label, client_id, config_json, enabled, updated_at, updated_by
		FROM oidc_providers WHERE id = $1
	`, id).Scan(&p.ID, &p.Type, &label, &p.ClientID, &p.ConfigJSON, &p.Enabled, &p.UpdatedAt, &p.UpdatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return Provider{}, ErrNotFound
	}
	if err != nil {
		return Provider{}, fmt.Errorf("oidc provider get: %w", err)
	}
	p.Label = label.String
	return p, nil
}

func (r *Repo) List(ctx context.Context) ([]Provider, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, type, label, client_id, config_json, enabled, updated_at, updated_by
		FROM oidc_providers ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("oidc provider list: %w", err)
	}
	defer rows.Close()
	var out []Provider
	for rows.Next() {
		var p Provider
		var label sql.NullString
		if err := rows.Scan(&p.ID, &p.Type, &label, &p.ClientID, &p.ConfigJSON, &p.Enabled, &p.UpdatedAt, &p.UpdatedBy); err != nil {
			return nil, err
		}
		p.Label = label.String
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) SetEnabled(ctx context.Context, id string, enabled bool, updatedBy string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE oidc_providers SET enabled = $2, updated_at = NOW(), updated_by = $3 WHERE id = $1
	`, id, enabled, updatedBy)
	if err != nil {
		return fmt.Errorf("oidc provider set enabled: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM oidc_providers WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("oidc provider delete: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Count(ctx context.Context) (int, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM oidc_providers`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// LegacySecretMigration scans rows where config_json is missing client_secret AND
// client_secret_encrypted is non-empty, decrypts the legacy column, and writes the
// re-encrypted "ENC:..." value into config_json["client_secret"]. Idempotent: rows
// already containing an ENC: client_secret are skipped. Used once on M1→M2 upgrade.
//
// The encrypter parameter is a function that wraps a plaintext string into the
// canonical ENC: form (typically (*crypto.KEK).EncryptString).
func (r *Repo) LegacySecretMigration(
	ctx context.Context,
	decrypt func(ciphertext []byte) ([]byte, error),
	encryptString func(plain string) (string, error),
) (migrated int, err error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, client_secret_encrypted, config_json
		FROM oidc_providers
		WHERE octet_length(client_secret_encrypted) > 0
	`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type todo struct {
		id  string
		ct  []byte
		cfg []byte
	}
	var batch []todo
	for rows.Next() {
		var t todo
		if err := rows.Scan(&t.id, &t.ct, &t.cfg); err != nil {
			return migrated, err
		}
		batch = append(batch, t)
	}
	for _, t := range batch {
		// Skip if config_json already has an encrypted client_secret.
		if hasEncryptedClientSecret(t.cfg) {
			continue
		}
		plain, derr := decrypt(t.ct)
		if derr != nil {
			return migrated, fmt.Errorf("decrypt %s: %w", t.id, derr)
		}
		enc, eerr := encryptString(string(plain))
		if eerr != nil {
			return migrated, fmt.Errorf("re-encrypt %s: %w", t.id, eerr)
		}
		if _, err := r.db.ExecContext(ctx, `
			UPDATE oidc_providers
			SET config_json = jsonb_set(config_json, '{client_secret}', to_jsonb($2::text), true),
			    client_secret_encrypted = E''::bytea
			WHERE id = $1
		`, t.id, enc); err != nil {
			return migrated, fmt.Errorf("update %s: %w", t.id, err)
		}
		migrated++
	}
	return migrated, nil
}

// hasEncryptedClientSecret returns true if the config_json bytes contain
// {"client_secret":"ENC:..."} at top level. Used to make the legacy migration idempotent.
func hasEncryptedClientSecret(cfg []byte) bool {
	// Cheap substring check is sufficient — JSON is generated by us; no escape concerns.
	return len(cfg) > 0 &&
		(bytesContains(cfg, []byte(`"client_secret":"ENC:`)) ||
			bytesContains(cfg, []byte(`"client_secret": "ENC:`)))
}

func bytesContains(haystack, needle []byte) bool {
	if len(needle) == 0 {
		return true
	}
	if len(haystack) < len(needle) {
		return false
	}
	for i := 0; i <= len(haystack)-len(needle); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
