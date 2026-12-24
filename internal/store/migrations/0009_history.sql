-- Performance history: one row per minute, kept 7 days. Times are Unix
-- seconds, not text like elsewhere, so a chart can group them with plain
-- arithmetic and a row stays small.
CREATE TABLE host_history (
    at           INTEGER PRIMARY KEY,
    cpu_percent  REAL NOT NULL,
    load1        REAL NOT NULL,
    memory_used  REAL NOT NULL,
    disk_used    REAL NOT NULL,
    net_received REAL NOT NULL,
    net_sent     REAL NOT NULL
);

-- WITHOUT ROWID stores the rows in primary key order, so one server's
-- minutes sit next to each other on disk.
CREATE TABLE server_history (
    server_id    INTEGER NOT NULL REFERENCES servers (id) ON DELETE CASCADE,
    at           INTEGER NOT NULL,
    cpu_cores    REAL NOT NULL,
    memory_used  REAL NOT NULL,
    net_received REAL NOT NULL,
    net_sent     REAL NOT NULL,
    disk_read    REAL NOT NULL,
    disk_written REAL NOT NULL,
    PRIMARY KEY (server_id, at)
) WITHOUT ROWID;