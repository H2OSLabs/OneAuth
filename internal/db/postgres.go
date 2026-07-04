package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// Pool wraps a *sql.DB with helper methods.
type Pool struct {
	DB *sql.DB
}

// New creates a new database connection pool.
func New(dsn string) (*Pool, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database DSN is empty")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Connection pool settings
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Pool{DB: db}, nil
}

// Close closes the database connection pool.
func (p *Pool) Close() error {
	return p.DB.Close()
}

// Migrate runs database migrations.
func (p *Pool) Migrate() error {
	log.Println("[DB] Running migrations...")

	migrations := []string{
		migrationV1AuditLogs,
		migrationV2OIDCProviders,
		migrationV3OIDCProvidersExtended,
		migrationV4OIDCProvidersBackfillType,
	}

	// Create migrations tracking table
	_, err := p.DB.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	for i, migration := range migrations {
		version := i + 1

		// Check if already applied
		var exists bool
		err := p.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check migration %d: %w", version, err)
		}
		if exists {
			continue
		}

		// Apply migration
		if _, err := p.DB.Exec(migration); err != nil {
			return fmt.Errorf("failed to apply migration %d: %w", version, err)
		}

		// Record migration
		if _, err := p.DB.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			return fmt.Errorf("failed to record migration %d: %w", version, err)
		}

		log.Printf("[DB] Applied migration v%d", version)
	}

	log.Println("[DB] Migrations complete")
	return nil
}

// V1: Audit logs table
const migrationV1AuditLogs = `
CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    timestamp   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_id    VARCHAR(255),
    actor_email VARCHAR(255),
    action      VARCHAR(50) NOT NULL,
    resource    VARCHAR(50) NOT NULL,
    resource_id VARCHAR(255),
    detail      JSONB,
    ip_address  VARCHAR(45),
    user_agent  TEXT
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs(resource, resource_id);
`

// V2: OIDC providers table — encrypted credentials managed via admin UI.
const migrationV2OIDCProviders = `
CREATE TABLE IF NOT EXISTS oidc_providers (
    id                       VARCHAR(32) PRIMARY KEY,
    client_id                VARCHAR(255) NOT NULL,
    client_secret_encrypted  BYTEA NOT NULL,
    enabled                  BOOLEAN NOT NULL DEFAULT TRUE,
    extra_claims             JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by               VARCHAR(64) NOT NULL DEFAULT ''
);
`

// V3: OIDC providers — schema evolution for M2 (multi-instance + free-form types).
//
// - Renames extra_claims (M1 reserved column) to config_json with broader semantic.
// - Adds 'type' column (Kratos provider type) and optional 'label' display name.
// - Widens 'id' to 64 chars to support multi-instance naming like "google-corp".
// - Backfills 'type' from 'id' for the 3 existing M1 rows.
//
// NOT included here: encryption-at-rest migration of client_secret_encrypted into
// config_json["client_secret"]. That requires KEK access and lives in a separate
// Go-level helper invoked from the OIDC-providers init path. The legacy
// client_secret_encrypted column is kept (BYTEA, default empty) for rollback safety;
// a future migration v4 will drop it.
// All statements are idempotent — safe to re-run if a previous attempt was applied
// out-of-band (e.g. via psql) without updating schema_migrations. The RENAME COLUMN
// is wrapped in a DO-block existence check because PostgreSQL doesn't support
// "RENAME COLUMN IF EXISTS" syntax directly.
const migrationV3OIDCProvidersExtended = `
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'oidc_providers' AND column_name = 'extra_claims'
    ) THEN
        ALTER TABLE oidc_providers RENAME COLUMN extra_claims TO config_json;
    END IF;
END $$;
ALTER TABLE oidc_providers ALTER COLUMN id TYPE VARCHAR(64);
ALTER TABLE oidc_providers ADD COLUMN IF NOT EXISTS type VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE oidc_providers ADD COLUMN IF NOT EXISTS label VARCHAR(128);
UPDATE oidc_providers SET type = id WHERE type = '';
ALTER TABLE oidc_providers ALTER COLUMN config_json SET DEFAULT '{}'::jsonb;
UPDATE oidc_providers SET config_json = '{}'::jsonb WHERE config_json = '[]'::jsonb;
ALTER TABLE oidc_providers ALTER COLUMN client_secret_encrypted SET DEFAULT E''::bytea;
`

// V4: re-run the type-from-id backfill.
//
// Migration v3 included `UPDATE oidc_providers SET type = id WHERE type = ''`,
// but only fixed rows that existed at v3 application time. Deployments where
// SeedIfEmpty (or any other INSERT path) ran AFTER v3 and produced rows whose
// type column ended up empty (e.g. an older binary whose Upsert SQL omitted the
// type column) keep type='' silently — the admin UI then can't match a
// FieldSpec and the edit modal renders only the display-name field.
//
// Idempotent: the predicate skips rows already populated. Cheap to re-run.
const migrationV4OIDCProvidersBackfillType = `
UPDATE oidc_providers SET type = id WHERE type = '';
`
