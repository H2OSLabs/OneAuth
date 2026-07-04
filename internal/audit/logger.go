package audit

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"
)

// Logger handles writing and querying audit logs.
type Logger struct {
	db *sql.DB
	ch chan Entry
}

// NewLogger creates a new audit logger with async write support.
// If db is nil, logging is disabled (no-op).
func NewLogger(db *sql.DB) *Logger {
	l := &Logger{
		db: db,
		ch: make(chan Entry, 200),
	}
	if db != nil {
		go l.processLoop()
	}
	return l
}

// Log queues an audit entry for async writing.
func (l *Logger) Log(entry Entry) {
	if l.db == nil {
		return
	}
	select {
	case l.ch <- entry:
	default:
		log.Printf("[Audit] WARNING: buffer full, dropping audit log: %s %s/%s", entry.Action, entry.Resource, entry.ResourceID)
	}
}

// processLoop writes audit entries from the channel to the database.
func (l *Logger) processLoop() {
	// Batch flush: accumulate up to 50 entries or flush every 1 second
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var batch []Entry

	flush := func() {
		if len(batch) == 0 {
			return
		}
		for _, e := range batch {
			l.write(e)
		}
		batch = batch[:0]
	}

	for {
		select {
		case entry, ok := <-l.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, entry)
			if len(batch) >= 50 {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (l *Logger) write(entry Entry) {
	var detailJSON []byte
	if entry.Detail != nil {
		var err error
		detailJSON, err = json.Marshal(entry.Detail)
		if err != nil {
			log.Printf("[Audit] Failed to marshal detail: %v", err)
			detailJSON = []byte("{}")
		}
	}

	_, err := l.db.Exec(`
		INSERT INTO audit_logs (actor_id, actor_email, action, resource, resource_id, detail, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, entry.ActorID, entry.ActorEmail, entry.Action, entry.Resource, entry.ResourceID, detailJSON, entry.IPAddress, entry.UserAgent)
	if err != nil {
		log.Printf("[Audit] Failed to write audit log: %v", err)
	}
}

// Query returns audit logs matching the given filter.
func (l *Logger) Query(filter Filter) ([]Log, int, error) {
	if l.db == nil {
		return []Log{}, 0, nil
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	// Build WHERE clause
	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if filter.ActorID != "" {
		where += " AND actor_id = $" + itoa(argIdx)
		args = append(args, filter.ActorID)
		argIdx++
	}
	if filter.Action != "" {
		where += " AND action = $" + itoa(argIdx)
		args = append(args, filter.Action)
		argIdx++
	}
	if filter.Resource != "" {
		where += " AND resource = $" + itoa(argIdx)
		args = append(args, filter.Resource)
		argIdx++
	}
	if filter.ResourceID != "" {
		where += " AND resource_id = $" + itoa(argIdx)
		args = append(args, filter.ResourceID)
		argIdx++
	}
	if filter.StartDate != "" {
		where += " AND timestamp >= $" + itoa(argIdx)
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		where += " AND timestamp < ($" + itoa(argIdx) + "::date + interval '1 day')"
		args = append(args, filter.EndDate)
		argIdx++
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) FROM audit_logs " + where
	if err := l.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch page
	offset := (filter.Page - 1) * filter.PerPage
	dataQuery := "SELECT id, timestamp, actor_id, actor_email, action, resource, resource_id, detail, ip_address, user_agent FROM audit_logs " +
		where + " ORDER BY timestamp DESC LIMIT $" + itoa(argIdx) + " OFFSET $" + itoa(argIdx+1)
	args = append(args, filter.PerPage, offset)

	rows, err := l.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []Log
	for rows.Next() {
		var entry Log
		var detailJSON sql.NullString
		var ipAddr sql.NullString
		var userAgent sql.NullString
		var actorID sql.NullString
		var actorEmail sql.NullString
		var resourceID sql.NullString

		if err := rows.Scan(&entry.ID, &entry.Timestamp, &actorID, &actorEmail, &entry.Action, &entry.Resource, &resourceID, &detailJSON, &ipAddr, &userAgent); err != nil {
			return nil, 0, err
		}

		entry.ActorID = actorID.String
		entry.ActorEmail = actorEmail.String
		entry.ResourceID = resourceID.String
		entry.IPAddress = ipAddr.String
		entry.UserAgent = userAgent.String

		if detailJSON.Valid && detailJSON.String != "" {
			json.Unmarshal([]byte(detailJSON.String), &entry.Detail)
		}

		logs = append(logs, entry)
	}

	if logs == nil {
		logs = []Log{}
	}

	return logs, total, nil
}

// itoa converts int to string without importing strconv to keep imports minimal.
func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}
