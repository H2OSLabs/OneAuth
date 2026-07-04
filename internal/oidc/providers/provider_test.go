package providers

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

// testDB returns a *sql.DB pointed at the local test postgres or skips the test if unavailable.
//
// Hygiene: a t.Cleanup hook runs TRUNCATE oidc_providers after every test (including
// on panic). The cleanup uses a fresh connection because the test body's defer
// db.Close() runs before t.Cleanup.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Skipf("postgres ping failed: %v", err)
	}
	_, _ = db.Exec(`
		CREATE TABLE IF NOT EXISTS oidc_providers (
			id VARCHAR(64) PRIMARY KEY,
			type VARCHAR(32) NOT NULL DEFAULT '',
			label VARCHAR(128),
			client_id VARCHAR(255) NOT NULL,
			config_json JSONB NOT NULL DEFAULT '{}',
			enabled BOOLEAN NOT NULL DEFAULT TRUE,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_by VARCHAR(64) NOT NULL DEFAULT '',
			client_secret_encrypted BYTEA NOT NULL DEFAULT E''::bytea
		);
		TRUNCATE oidc_providers;
	`)
	t.Cleanup(func() {
		c, err := sql.Open("postgres", dsn)
		if err != nil {
			t.Logf("test cleanup: open: %v", err)
			return
		}
		defer c.Close()
		if _, err := c.Exec("TRUNCATE oidc_providers"); err != nil {
			t.Logf("test cleanup: TRUNCATE oidc_providers failed: %v", err)
		}
	})
	return db
}

func TestRepo_UpsertAndGet_NewSchema(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	ctx := context.Background()

	configJSON, _ := json.Marshal(map[string]any{"scopes": "openid email", "client_secret": "ENC:xxx"})
	if err := r.Upsert(ctx, Provider{
		ID:         "microsoft-corp",
		Type:       "microsoft",
		Label:      "Microsoft (Corp Tenant)",
		ClientID:   "abc",
		ConfigJSON: configJSON,
		Enabled:    true,
		UpdatedBy:  "test:user",
	}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	p, err := r.Get(ctx, "microsoft-corp")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if p.Type != "microsoft" || p.Label != "Microsoft (Corp Tenant)" || p.ClientID != "abc" {
		t.Fatalf("unexpected provider: %+v", p)
	}
	var cfg map[string]any
	_ = json.Unmarshal(p.ConfigJSON, &cfg)
	if cfg["scopes"] != "openid email" || cfg["client_secret"] != "ENC:xxx" {
		t.Fatalf("config_json roundtrip lost data: %v", cfg)
	}
}

func TestRepo_Get_NotFound(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	if _, err := r.Get(context.Background(), "missing"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepo_List_OrderedByID(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	ctx := context.Background()
	for _, id := range []string{"wechat", "google", "github"} {
		_ = r.Upsert(ctx, Provider{ID: id, Type: id, ClientID: id + "-cid", ConfigJSON: []byte("{}"), Enabled: true})
	}
	all, err := r.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 3 || all[0].ID != "github" || all[1].ID != "google" || all[2].ID != "wechat" {
		t.Fatalf("unexpected list order: %+v", all)
	}
}

func TestRepo_Delete(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	ctx := context.Background()
	_ = r.Upsert(ctx, Provider{ID: "tmp", Type: "google", ClientID: "x", ConfigJSON: []byte("{}"), Enabled: true})
	if err := r.Delete(ctx, "tmp"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.Get(ctx, "tmp"); err != ErrNotFound {
		t.Fatalf("expected gone after Delete, got: %v", err)
	}
}

func TestRepo_SetEnabled(t *testing.T) {
	db := testDB(t)
	defer db.Close()
	r := NewRepo(db)
	ctx := context.Background()
	_ = r.Upsert(ctx, Provider{ID: "google", Type: "google", ClientID: "x", ConfigJSON: []byte("{}"), Enabled: true})
	if err := r.SetEnabled(ctx, "google", false, "test:user"); err != nil {
		t.Fatalf("SetEnabled: %v", err)
	}
	p, _ := r.Get(ctx, "google")
	if p.Enabled {
		t.Fatal("expected enabled=false after SetEnabled(false)")
	}
}
