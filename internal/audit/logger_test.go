package audit

import (
	"testing"
)

func TestNewLogger_NilDB(t *testing.T) {
	l := NewLogger(nil)
	if l == nil {
		t.Fatal("NewLogger(nil) should return a non-nil logger")
	}

	// Log should not panic with nil DB
	l.Log(Entry{
		ActorID:    "test",
		Action:     "test.action",
		Resource:   "test",
		ResourceID: "123",
	})
}

func TestNewLogger_NilDB_Query(t *testing.T) {
	l := NewLogger(nil)

	logs, total, err := l.Query(Filter{Page: 1, PerPage: 20})
	if err != nil {
		t.Fatalf("Query with nil DB should not error, got: %v", err)
	}
	if total != 0 {
		t.Fatalf("expected total=0 with nil DB, got %d", total)
	}
	if len(logs) != 0 {
		t.Fatalf("expected empty logs with nil DB, got %d", len(logs))
	}
}

func TestFilter_Defaults(t *testing.T) {
	l := NewLogger(nil)

	// Page < 1 should default to 1
	logs, _, err := l.Query(Filter{Page: 0, PerPage: 0})
	if err != nil {
		t.Fatal(err)
	}
	if logs == nil {
		t.Fatal("logs should be empty slice, not nil")
	}
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{9, "9"},
		{10, "10"},
		{42, "42"},
		{100, "100"},
		{255, "255"},
	}

	for _, tc := range tests {
		got := itoa(tc.input)
		if got != tc.expected {
			t.Errorf("itoa(%d) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestEntry_Fields(t *testing.T) {
	e := Entry{
		ActorID:    "user-123",
		ActorEmail: "admin@example.com",
		Action:     ActionUserDelete,
		Resource:   "user",
		ResourceID: "user-456",
		Detail:     map[string]interface{}{"reason": "test"},
		IPAddress:  "192.168.1.1",
		UserAgent:  "test-agent",
	}

	if e.Action != "user.delete" {
		t.Errorf("expected action 'user.delete', got %q", e.Action)
	}
	if e.Detail["reason"] != "test" {
		t.Error("detail should contain reason")
	}
}

func TestLog_NilDB_BufferFull(t *testing.T) {
	l := NewLogger(nil)

	// Logging many entries should not block or panic
	for i := 0; i < 500; i++ {
		l.Log(Entry{
			ActorID:    "test",
			Action:     "test.action",
			Resource:   "test",
			ResourceID: "123",
		})
	}
}

func TestFilter_Pagination(t *testing.T) {
	l := NewLogger(nil)

	// PerPage > 100 should be capped to 20
	logs, total, err := l.Query(Filter{Page: 1, PerPage: 500})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("expected total=0, got %d", total)
	}
	if logs == nil {
		t.Fatal("logs should be empty slice, not nil")
	}
}

func TestFilter_AllFields(t *testing.T) {
	l := NewLogger(nil)

	// Exercise all filter fields (nil DB returns empty, but ensures no panic)
	_, _, err := l.Query(Filter{
		Page:       2,
		PerPage:    10,
		StartDate:  "2026-01-01",
		EndDate:    "2026-12-31",
		ActorID:    "actor-123",
		Action:     "user.delete",
		Resource:   "user",
		ResourceID: "res-456",
	})
	if err != nil {
		t.Fatalf("Query with all filter fields should not error: %v", err)
	}
}

func TestLog_StructFields(t *testing.T) {
	log := Log{
		ID:         1,
		ActorID:    "a",
		ActorEmail: "a@b.com",
		Action:     "user.create",
		Resource:   "user",
		ResourceID: "u-1",
		Detail:     map[string]interface{}{"key": "value"},
		IPAddress:  "1.2.3.4",
		UserAgent:  "go-test",
	}

	if log.ID != 1 {
		t.Error("ID should be 1")
	}
	if log.Detail["key"] != "value" {
		t.Error("Detail should contain key=value")
	}
}

func TestActionConstants(t *testing.T) {
	// Verify all action constants are non-empty and follow naming convention
	actions := []string{
		ActionUserUpdate,
		ActionUserDelete,
		ActionUserBlock,
		ActionUserUnblock,
		ActionClientCreate,
		ActionClientUpdate,
		ActionClientDelete,
		ActionScopeCreate,
		ActionScopeUpdate,
		ActionScopeDelete,
		ActionAdminLogin,
	}

	for _, a := range actions {
		if a == "" {
			t.Error("action constant should not be empty")
		}
		// All should contain a dot separator
		found := false
		for _, c := range a {
			if c == '.' {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("action %q should contain a dot separator", a)
		}
	}
}
