package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Port is one port a server publishes: HostPort on the machine maps to
// ContainerPort inside the container.
type Port struct {
	HostPort      int
	ContainerPort int
	Protocol      string
}

// Server is a row from the servers table plus its ports.
type Server struct {
	ID          int64
	Name        string
	Game        string // template key, e.g. "minecraft"
	ContainerID string // "" until the container exists
	CreatedBy   int64  // user id; 0 if that user was deleted
	CreatedAt   time.Time
	Ports       []Port
	Settings    map[string]string // game settings, stored as JSON
	Limits      Limits
}

// Limits is the most a server may use of the machine. 0 means no limit.
type Limits struct {
	MemoryMB int64
	CPUCores float64 // 1.5 is one and a half cores
}

var (
	// ErrServerNameTaken is returned by CreateServer for a duplicate name.
	ErrServerNameTaken = errors.New("server name already taken")

	// ErrPortInUse is returned by CreateServer when another server already
	// publishes one of the host ports.
	ErrPortInUse = errors.New("host port already in use")
)

// CreateServer inserts a server and its ports in one transaction, so a
// failure leaves no half-created server behind. It returns the new id.
func (s *Store) CreateServer(ctx context.Context, srv Server) (int64, error) {
	settings, err := json.Marshal(nonNil(srv.Settings))
	if err != nil {
		return 0, fmt.Errorf("encode settings: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() // does nothing once Commit has succeeded

	query := `INSERT INTO servers (name, game, container_id, created_by, settings, memory_mb, cpu_cores)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := tx.ExecContext(ctx, query, srv.Name, srv.Game, srv.ContainerID, nullID(srv.CreatedBy), settings,
		srv.Limits.MemoryMB, srv.Limits.CPUCores)
	if isSQLiteCode(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
		return 0, ErrServerNameTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert server: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("server id: %w", err)
	}

	query = `INSERT INTO server_ports (server_id, host_port, container_port, protocol) VALUES (?, ?, ?, ?)`
	for _, p := range srv.Ports {

		_, err := tx.ExecContext(ctx, query, id, p.HostPort, p.ContainerPort, p.Protocol)
		if isSQLiteCode(err, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY) {
			return 0, fmt.Errorf("%w: %d/%s", ErrPortInUse, p.HostPort, p.Protocol)
		}
		if err != nil {
			return 0, fmt.Errorf("insert port: %d/%s: %w", p.HostPort, p.Protocol, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return id, nil
}

// GetServer returns one server with its ports, or ErrNotFound.
func (s *Store) GetServer(ctx context.Context, id int64) (Server, error) {
	query := `SELECT id, name, game, container_id, created_by, created_at, settings, memory_mb, cpu_cores FROM servers WHERE id = ?`

	row := s.db.QueryRowContext(ctx, query, id)

	srv, err := scanServer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Server{}, ErrNotFound
	}
	if err != nil {
		return Server{}, fmt.Errorf("get server %d: %w", id, err)
	}

	ports, err := s.portsByServer(ctx, "WHERE server_id = ?", id)
	if err != nil {
		return Server{}, err
	}
	srv.Ports = ports[id]
	return srv, nil
}

// ListServers returns every server with its ports, oldest first. It uses
// two queries (servers, then all ports) instead of one query per server.
func (s *Store) ListServers(ctx context.Context) ([]Server, error) {
	query := `SELECT id, name, game, container_id, created_by, created_at, settings, memory_mb, cpu_cores FROM servers ORDER BY id`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}
	defer rows.Close()

	var servers []Server
	for rows.Next() {
		srv, err := scanServer(rows)
		if err != nil {
			return nil, fmt.Errorf("scan server: %w", err)
		}

		servers = append(servers, srv)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate servers: %w", err)
	}

	ports, err := s.portsByServer(ctx, "")
	if err != nil {
		return nil, err
	}

	for i := range servers {
		servers[i].Ports = ports[servers[i].ID]
	}

	return servers, nil
}

// SetContainerID records the Docker container that runs server id.
func (s *Store) SetContainerID(ctx context.Context, id int64, containerID string) error {
	query := `UPDATE servers SET container_id = ? WHERE id = ?`

	res, err := s.db.ExecContext(ctx, query, containerID, id)
	if err != nil {
		return fmt.Errorf("set container id: %w", err)
	}

	return mustAffectOne(res)
}

// DeleteServer removes a server; its ports go with it (ON DELETE CASCADE).
// It returns ErrNotFound if there was no such server.
func (s *Store) DeleteServer(ctx context.Context, id int64) error {
	query := `DELETE FROM servers WHERE id = ?`

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete server: %w", err)
	}

	return mustAffectOne(res)
}

// scanner is satisfied by both *sql.Row and *sql.Rows, so scanServer
// works for single-row and multi-row queries alike.
type scanner interface {
	Scan(dest ...any) error
}

func scanServer(sc scanner) (Server, error) {
	var (
		srv       Server
		createdBy sql.NullInt64 // NULL when the creating user was deleted
		created   string
		settings  string // JSON object
	)

	if err := sc.Scan(&srv.ID, &srv.Name, &srv.Game, &srv.ContainerID, &createdBy, &created, &settings,
		&srv.Limits.MemoryMB, &srv.Limits.CPUCores); err != nil {
		return Server{}, err
	}

	if err := json.Unmarshal([]byte(settings), &srv.Settings); err != nil {
		return Server{}, fmt.Errorf("decode settings: %w", err)
	}

	srv.CreatedBy = createdBy.Int64

	t, err := time.Parse(timeFormat, created)
	if err != nil {
		return Server{}, fmt.Errorf("parse created_at: %w", err)
	}

	srv.CreatedAt = t
	return srv, nil
}

// portsByServer loads ports, optionally filtered by where, grouped by
// server id.
func (s *Store) portsByServer(ctx context.Context, where string, args ...any) (map[int64][]Port, error) {
	query := `SELECT server_id, host_port, container_port, protocol FROM server_ports ` + where +
		` ORDER BY server_id, host_port, protocol`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list ports: %w", err)
	}
	defer rows.Close()

	ports := make(map[int64][]Port)
	for rows.Next() {
		var (
			id int64
			p  Port
		)
		if err := rows.Scan(&id, &p.HostPort, &p.ContainerPort, &p.Protocol); err != nil {
			return nil, fmt.Errorf("scan port: %w", err)
		}
		ports[id] = append(ports[id], p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ports: %w", err)
	}
	return ports, nil
}

// ReplaceContainer records a server's new container and the settings and
// limits it was created with, in one statement, so they never disagree.
func (s *Store) ReplaceContainer(ctx context.Context, id int64, containerID string, settings map[string]string, limits Limits) error {
	encoded, err := json.Marshal(nonNil(settings))
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}

	query := `UPDATE servers SET container_id = ?, settings = ?, memory_mb = ?, cpu_cores = ? WHERE id = ?`

	res, err := s.db.ExecContext(ctx, query, containerID, string(encoded), limits.MemoryMB, limits.CPUCores, id)
	if err != nil {
		return fmt.Errorf("replace container: %w", err)
	}

	return mustAffectOne(res)
}

// nullID stores 0 as SQL NULL, for optional foreign keys.
func nullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: id != 0}
}

// nonNil returns m, or an empty map when m is nil, so it encodes as {}
// rather than null.
func nonNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}

	return m
}

// mustAffectOne turns "no row matched" into ErrNotFound.
func mustAffectOne(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

// isSQLiteCode reports whether err is a SQLite error with the given
// extended result code, such as SQLITE_CONSTRAINT_UNIQUE.
func isSQLiteCode(err error, code int) bool {
	var sqlErr *sqlite.Error

	return errors.As(err, &sqlErr) && sqlErr.Code() == code
}
