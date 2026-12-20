package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// AuditEvent is a row from the audit_events table.
type AuditEvent struct {
	ID        int64
	At        time.Time
	ActorID   int64 // 0 when nobody was logged in, or the user was deleted
	ActorName string
	Action    string
	Target    string
	Detail    string
	IP        string
}

// AuditFilter narrows ListAuditEvents. Zero values mean "any".
type AuditFilter struct {
	Limit  int    // how many to return; must be > 0
	Before int64  // only events with a smaller id (the paging cursor)
	Action string // e.g. "server.start"
	Actor  string // username
}

// InsertAuditEvent stores one event and returns its id.
func (s *Store) InsertAuditEvent(ctx context.Context, e AuditEvent) (int64, error) {
	query := `INSERT INTO audit_events (at, actor_id, actor_name, action, target, detail, ip)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	// sql.NullInt64 writes NULL when Valid is false: no user behind it.
	actor := sql.NullInt64{Int64: e.ActorID, Valid: e.ActorID != 0}

	res, err := s.db.ExecContext(ctx, query,
		e.At.UTC().Format(timeFormat), actor, e.ActorName, e.Action, e.Target, e.Detail, e.IP)
	if err != nil {
		return 0, fmt.Errorf("insert audit event: %w", err)
	}
	return res.LastInsertId()
}

// ListAuditEvents returns events matching f, newest first.
func (s *Store) ListAuditEvents(ctx context.Context, f AuditFilter) ([]AuditEvent, error) {
	// Build the WHERE clause from the filters that are set. Values always
	// go in args as ? placeholders, never into the SQL text itself.
	var (
		where []string
		args  []any
	)

	if f.Before > 0 {
		where = append(where, "id < ?")
		args = append(args, f.Before)
	}
	if f.Action != "" {
		where = append(where, "action = ?")
		args = append(args, f.Action)
	}
	if f.Actor != "" {
		where = append(where, "actor_name = ?")
		args = append(args, f.Actor)
	}

	query := `SELECT id, at, actor_id, actor_name, action, target, detail, ip FROM audit_events`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, f.Limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()

	var events []AuditEvent

	for rows.Next() {
		var (
			e     AuditEvent
			at    string
			actor sql.NullInt64
		)

		if err := rows.Scan(&e.ID, &at, &actor, &e.ActorName, &e.Action, &e.Target, &e.Detail, &e.IP); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		if e.At, err = time.Parse(timeFormat, at); err != nil {
			return nil, fmt.Errorf("parse at for audit event %d: %w", e.ID, err)
		}
		e.ActorID = actor.Int64 // 0 when NULL
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit events: %w", err)
	}

	return events, nil

}

// DeleteAuditEventsBefore removes events older than t and returns how
// many were removed.
func (s *Store) DeleteAuditEventsBefore(ctx context.Context, t time.Time) (int64, error) {
	query := `DELETE FROM audit_events WHERE at < ?`

	res, err := s.db.ExecContext(ctx, query, t.UTC().Format(timeFormat))
	if err != nil {
		return 0, fmt.Errorf("delete old audit events: %w", err)
	}
	return res.RowsAffected()
}
