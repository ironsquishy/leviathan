package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// HostPoint is the machine's average use over some time: one minute when
// it's saved, longer when it's read for a chart.
type HostPoint struct {
	At          time.Time
	CPUPercent  float64
	CPUPeak     float64 // the busiest minute; only set when reading
	Load1       float64
	MemoryUsed  float64
	DiskUsed    float64
	NetReceived float64
	NetSent     float64
}

// ServerPoint is the same for one game server.
type ServerPoint struct {
	At          time.Time
	CPUCores    float64
	CPUPeak     float64 // the busiest minute; only set when reading
	MemoryUsed  float64
	NetReceived float64
	NetSent     float64
	DiskRead    float64
	DiskWritten float64
}

// SaveHistory stores one minute: the machine (nil if it wasn't measured)
// and each running server by id. All rows go in one transaction, so the
// disk is written once a minute rather than once per server.
func (s *Store) SaveHistory(ctx context.Context, at time.Time, host *HostPoint, servers map[int64]ServerPoint) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("save history: %w", err)
	}
	defer tx.Rollback()

	// OR REPLACE: if the clock was set back, the newer measurement wins.
	if host != nil {
		query := `INSERT OR REPLACE INTO host_history
			(at, cpu_percent, load1, memory_used, disk_used, net_received, net_sent)
			VALUES (?, ?, ?, ?, ?, ?, ?)`

		if _, err := tx.ExecContext(ctx, query, at.Unix(), host.CPUPercent, host.Load1, host.MemoryUsed, host.DiskUsed, host.NetReceived, host.NetSent); err != nil {
			return fmt.Errorf("save history: %w", err)
		}
	}

	// The SELECT gives no row when the server was deleted a moment ago, so
	// that one is skipped instead of failing the whole minute.
	query := `INSERT OR REPLACE INTO server_history
		(server_id, at, cpu_cores, memory_used, net_received, net_sent, disk_read, disk_written)
		SELECT id, ?, ?, ?, ?, ?, ?, ? FROM servers WHERE id = ?`

	for id, p := range servers {
		if _, err := tx.ExecContext(ctx, query, at.Unix(), p.CPUCores, p.MemoryUsed,
			p.NetReceived, p.NetSent, p.DiskRead, p.DiskWritten, id); err != nil {

			return fmt.Errorf("save history of server %d: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("save history: %w", err)
	}
	return nil
}

// HostHistory returns the machine's use since from, oldest first, as one
// averaged point per step. Times without data have no point.
func (s *Store) HostHistory(ctx context.Context, from time.Time, step time.Duration) ([]HostPoint, error) {
	// Dividing whole numbers drops the rest, so at / 300 * 300 is the same
	// for every row in the same 5 minutes. That's the group.
	query := `SELECT at / ?1 * ?1 AS bucket, avg(cpu_percent), max(cpu_percent), avg(load1),
			avg(memory_used), avg(disk_used), avg(net_received), avg(net_sent)
		FROM host_history WHERE at >= ?2
		GROUP BY bucket ORDER BY bucket`

	rows, err := s.db.QueryContext(ctx, query, seconds(step), from.Unix())
	if err != nil {
		return nil, fmt.Errorf("host history: %w", err)
	}
	defer rows.Close()

	var points []HostPoint
	for rows.Next() {
		var (
			p  HostPoint
			at int64
		)
		if err := rows.Scan(&at, &p.CPUPercent, &p.CPUPeak, &p.Load1,
			&p.MemoryUsed, &p.DiskUsed, &p.NetReceived, &p.NetSent); err != nil {
			return nil, fmt.Errorf("scan host history: %w", err)
		}
		p.At = time.Unix(at, 0).UTC()
		points = append(points, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate host history: %w", err)
	}

	return points, nil
}

// ServerHistory is HostHistory for one game server. Times when the server
// was stopped have no point.
func (s *Store) ServerHistory(ctx context.Context, id int64, from time.Time, step time.Duration) ([]ServerPoint, error) {
	query := `SELECT at / ?1 * ?1 AS bucket, avg(cpu_cores), max(cpu_cores),
			avg(memory_used), avg(net_received), avg(net_sent), avg(disk_read), avg(disk_written)
		FROM server_history WHERE server_id = ?3 AND at >= ?2
		GROUP BY bucket ORDER BY bucket`

	rows, err := s.db.QueryContext(ctx, query, seconds(step), from.Unix(), id)
	if err != nil {
		return nil, fmt.Errorf("server history: %w", err)
	}
	defer rows.Close()

	var points []ServerPoint
	for rows.Next() {
		var (
			p  ServerPoint
			at int64
		)
		if err := rows.Scan(&at, &p.CPUCores, &p.CPUPeak,
			&p.MemoryUsed, &p.NetReceived, &p.NetSent, &p.DiskRead, &p.DiskWritten); err != nil {
			return nil, fmt.Errorf("scan server history: %w", err)
		}
		p.At = time.Unix(at, 0).UTC()
		points = append(points, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate server history: %w", err)
	}
	return points, nil
}

// DeleteHistoryBefore removes every minute older than t.
func (s *Store) DeleteHistoryBefore(ctx context.Context, t time.Time) error {
	_, hostErr := s.db.ExecContext(ctx, `DELETE FROM host_history WHERE at < ?`, t.Unix())
	_, serverErr := s.db.ExecContext(ctx, `DELETE FROM server_history WHERE at < ?`, t.Unix())
	if err := errors.Join(hostErr, serverErr); err != nil {
		return fmt.Errorf("delete old history: %w", err)
	}

	return nil
}

// seconds turns a duration into whole seconds, the unit of the at column.
func seconds(d time.Duration) int64 {
	return int64(d / time.Second)
}
