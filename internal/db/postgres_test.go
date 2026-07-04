package db

import (
	"testing"
)

func TestNew_EmptyDSN(t *testing.T) {
	_, err := New("")
	if err == nil {
		t.Fatal("New with empty DSN should return error")
	}
}

func TestNew_InvalidDSN(t *testing.T) {
	// Invalid DSN should fail on ping (connection refused)
	_, err := New("postgres://invalid:invalid@localhost:59999/nonexistent?sslmode=disable&connect_timeout=1")
	if err == nil {
		t.Fatal("New with invalid DSN should return error")
	}
}

func TestMigrationSQL_NotEmpty(t *testing.T) {
	if migrationV1AuditLogs == "" {
		t.Fatal("migration SQL should not be empty")
	}
}
