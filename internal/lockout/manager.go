package lockout

import (
	"log"
	"sync"
	"time"
)

// Manager tracks per-user login failures and enforces account lockout.
type Manager struct {
	mu        sync.Mutex
	accounts  map[string]*accountState
	threshold int
	duration  time.Duration
}

type accountState struct {
	failures  int
	lockedAt  time.Time
	lastFail  time.Time
}

// Status represents the lockout status of an account.
type Status struct {
	Identifier    string    `json:"identifier"`
	Failures      int       `json:"failures"`
	Locked        bool      `json:"locked"`
	LockedUntil   time.Time `json:"locked_until,omitempty"`
	RemainingSeconds int    `json:"remaining_seconds,omitempty"`
}

// NewManager creates a lockout manager.
// threshold: number of consecutive failures before lockout (0 = disabled).
// duration: how long the lockout lasts.
func NewManager(threshold int, duration time.Duration) *Manager {
	m := &Manager{
		accounts:  make(map[string]*accountState),
		threshold: threshold,
		duration:  duration,
	}
	if threshold > 0 {
		go m.cleanupLoop()
	}
	return m
}

// IsLocked checks if the given identifier is currently locked out.
func (m *Manager) IsLocked(identifier string) (bool, time.Time) {
	if m.threshold <= 0 || identifier == "" {
		return false, time.Time{}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	state, ok := m.accounts[identifier]
	if !ok {
		return false, time.Time{}
	}

	if state.lockedAt.IsZero() {
		return false, time.Time{}
	}

	lockedUntil := state.lockedAt.Add(m.duration)
	if time.Now().After(lockedUntil) {
		// Lock expired, reset
		delete(m.accounts, identifier)
		return false, time.Time{}
	}

	return true, lockedUntil
}

// RecordFailure records a failed login attempt.
// Returns true if the account is now locked.
func (m *Manager) RecordFailure(identifier string) bool {
	if m.threshold <= 0 || identifier == "" {
		return false
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	state, ok := m.accounts[identifier]
	if !ok {
		state = &accountState{}
		m.accounts[identifier] = state
	}

	// If already locked, don't increment further
	if !state.lockedAt.IsZero() {
		lockedUntil := state.lockedAt.Add(m.duration)
		if time.Now().Before(lockedUntil) {
			return true
		}
		// Lock expired, reset and start fresh
		state.failures = 0
		state.lockedAt = time.Time{}
	}

	state.failures++
	state.lastFail = time.Now()

	if state.failures >= m.threshold {
		state.lockedAt = time.Now()
		log.Printf("[Lockout] Account locked: %s (after %d failures, locked for %s)", identifier, state.failures, m.duration)
		return true
	}

	return false
}

// RecordSuccess resets the failure counter for a successful login.
func (m *Manager) RecordSuccess(identifier string) {
	if m.threshold <= 0 || identifier == "" {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.accounts, identifier)
}

// Unlock manually clears the lockout for an identifier.
func (m *Manager) Unlock(identifier string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.accounts, identifier)
	log.Printf("[Lockout] Account manually unlocked: %s", identifier)
}

// GetStatus returns the current lockout status for an identifier.
func (m *Manager) GetStatus(identifier string) Status {
	s := Status{Identifier: identifier}
	if m.threshold <= 0 || identifier == "" {
		return s
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	state, ok := m.accounts[identifier]
	if !ok {
		return s
	}

	s.Failures = state.failures

	if !state.lockedAt.IsZero() {
		lockedUntil := state.lockedAt.Add(m.duration)
		if time.Now().Before(lockedUntil) {
			s.Locked = true
			s.LockedUntil = lockedUntil
			s.RemainingSeconds = int(time.Until(lockedUntil).Seconds())
		}
	}

	return s
}

// ListLocked returns all currently locked identifiers.
func (m *Manager) ListLocked() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()

	var locked []Status
	now := time.Now()

	for id, state := range m.accounts {
		if state.lockedAt.IsZero() {
			continue
		}
		lockedUntil := state.lockedAt.Add(m.duration)
		if now.Before(lockedUntil) {
			locked = append(locked, Status{
				Identifier:       id,
				Failures:         state.failures,
				Locked:           true,
				LockedUntil:      lockedUntil,
				RemainingSeconds: int(time.Until(lockedUntil).Seconds()),
			})
		}
	}

	return locked
}

// cleanupLoop periodically removes expired lockout entries.
func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for id, state := range m.accounts {
			// Remove entries where: no lock and last failure > 1 hour ago,
			// or lock expired > duration ago
			if state.lockedAt.IsZero() {
				if now.Sub(state.lastFail) > time.Hour {
					delete(m.accounts, id)
				}
			} else {
				lockedUntil := state.lockedAt.Add(m.duration)
				if now.After(lockedUntil.Add(m.duration)) {
					delete(m.accounts, id)
				}
			}
		}
		m.mu.Unlock()
	}
}
