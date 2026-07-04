package lockout

import (
	"testing"
	"time"
)

func TestNewManager_Disabled(t *testing.T) {
	m := NewManager(0, time.Minute)

	// Everything should be no-op when disabled
	locked, _ := m.IsLocked("user@test.com")
	if locked {
		t.Fatal("should not be locked when disabled")
	}

	wasLocked := m.RecordFailure("user@test.com")
	if wasLocked {
		t.Fatal("RecordFailure should return false when disabled")
	}

	m.RecordSuccess("user@test.com") // should not panic
	m.Unlock("user@test.com")        // should not panic
}

func TestRecordFailure_UnderThreshold(t *testing.T) {
	m := NewManager(5, time.Minute)

	for i := 0; i < 4; i++ {
		locked := m.RecordFailure("user@test.com")
		if locked {
			t.Fatalf("should not be locked after %d failures (threshold=5)", i+1)
		}
	}

	locked, _ := m.IsLocked("user@test.com")
	if locked {
		t.Fatal("should not be locked below threshold")
	}
}

func TestRecordFailure_AtThreshold(t *testing.T) {
	m := NewManager(3, time.Minute)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com")

	locked := m.RecordFailure("user@test.com") // 3rd = threshold
	if !locked {
		t.Fatal("should be locked at threshold")
	}

	isLocked, lockedUntil := m.IsLocked("user@test.com")
	if !isLocked {
		t.Fatal("IsLocked should return true")
	}
	if lockedUntil.IsZero() {
		t.Fatal("lockedUntil should not be zero")
	}
}

func TestRecordFailure_AlreadyLocked(t *testing.T) {
	m := NewManager(2, time.Minute)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com") // locked now

	// Additional failures while locked should still return true
	locked := m.RecordFailure("user@test.com")
	if !locked {
		t.Fatal("should still report locked")
	}
}

func TestRecordSuccess_ResetsCounter(t *testing.T) {
	m := NewManager(3, time.Minute)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com")

	m.RecordSuccess("user@test.com")

	// Should be able to fail again from 0
	locked := m.RecordFailure("user@test.com")
	if locked {
		t.Fatal("should not be locked after success reset")
	}
}

func TestLockExpiration(t *testing.T) {
	m := NewManager(2, 50*time.Millisecond) // very short lock duration

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com") // locked

	locked, _ := m.IsLocked("user@test.com")
	if !locked {
		t.Fatal("should be locked immediately")
	}

	time.Sleep(60 * time.Millisecond)

	locked, _ = m.IsLocked("user@test.com")
	if locked {
		t.Fatal("lock should have expired")
	}
}

func TestUnlock_Manual(t *testing.T) {
	m := NewManager(2, time.Hour)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com") // locked

	locked, _ := m.IsLocked("user@test.com")
	if !locked {
		t.Fatal("should be locked")
	}

	m.Unlock("user@test.com")

	locked, _ = m.IsLocked("user@test.com")
	if locked {
		t.Fatal("should be unlocked after manual unlock")
	}
}

func TestDifferentIdentifiers(t *testing.T) {
	m := NewManager(2, time.Minute)

	m.RecordFailure("alice@test.com")
	m.RecordFailure("alice@test.com") // locked

	locked, _ := m.IsLocked("alice@test.com")
	if !locked {
		t.Fatal("alice should be locked")
	}

	locked, _ = m.IsLocked("bob@test.com")
	if locked {
		t.Fatal("bob should NOT be locked")
	}
}

func TestGetStatus_NotTracked(t *testing.T) {
	m := NewManager(5, time.Minute)

	status := m.GetStatus("unknown@test.com")
	if status.Locked {
		t.Fatal("unknown user should not be locked")
	}
	if status.Failures != 0 {
		t.Fatal("unknown user should have 0 failures")
	}
}

func TestGetStatus_WithFailures(t *testing.T) {
	m := NewManager(5, time.Minute)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com")

	status := m.GetStatus("user@test.com")
	if status.Failures != 2 {
		t.Fatalf("expected 2 failures, got %d", status.Failures)
	}
	if status.Locked {
		t.Fatal("should not be locked yet")
	}
}

func TestGetStatus_Locked(t *testing.T) {
	m := NewManager(2, time.Minute)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com")

	status := m.GetStatus("user@test.com")
	if !status.Locked {
		t.Fatal("should be locked")
	}
	if status.RemainingSeconds <= 0 {
		t.Fatal("remaining seconds should be positive")
	}
	if status.LockedUntil.IsZero() {
		t.Fatal("locked_until should not be zero")
	}
}

func TestListLocked(t *testing.T) {
	m := NewManager(2, time.Minute)

	// Lock two accounts
	m.RecordFailure("alice@test.com")
	m.RecordFailure("alice@test.com")
	m.RecordFailure("bob@test.com")
	m.RecordFailure("bob@test.com")

	// Charlie has failures but not locked
	m.RecordFailure("charlie@test.com")

	locked := m.ListLocked()
	if len(locked) != 2 {
		t.Fatalf("expected 2 locked accounts, got %d", len(locked))
	}

	ids := make(map[string]bool)
	for _, s := range locked {
		ids[s.Identifier] = true
		if !s.Locked {
			t.Errorf("%s should be marked as locked", s.Identifier)
		}
	}
	if !ids["alice@test.com"] || !ids["bob@test.com"] {
		t.Error("locked list should contain alice and bob")
	}
}

func TestListLocked_Empty(t *testing.T) {
	m := NewManager(5, time.Minute)

	locked := m.ListLocked()
	if locked != nil && len(locked) != 0 {
		t.Fatalf("expected empty list, got %d", len(locked))
	}
}

func TestEmptyIdentifier(t *testing.T) {
	m := NewManager(2, time.Minute)

	// Empty identifier should be no-op
	locked := m.RecordFailure("")
	if locked {
		t.Fatal("empty identifier should not be locked")
	}

	isLocked, _ := m.IsLocked("")
	if isLocked {
		t.Fatal("empty identifier should not be locked")
	}
}

func TestLockExpiration_ThenNewFailures(t *testing.T) {
	m := NewManager(2, 50*time.Millisecond)

	m.RecordFailure("user@test.com")
	m.RecordFailure("user@test.com") // locked

	time.Sleep(60 * time.Millisecond) // wait for lock to expire

	// IsLocked cleans up expired locks
	locked, _ := m.IsLocked("user@test.com")
	if locked {
		t.Fatal("lock should have expired")
	}

	// Can fail and lock again
	m.RecordFailure("user@test.com")
	locked2 := m.RecordFailure("user@test.com")
	if !locked2 {
		t.Fatal("should be locked again after new failures")
	}
}
