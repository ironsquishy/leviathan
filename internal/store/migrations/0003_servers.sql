-- One row per game server Leviathan manages. Its live status (running,
-- stopped) is not stored: Docker is the source of truth for that.
CREATE TABLE servers (
    id           INTEGER PRIMARY KEY,
    name         TEXT    NOT NULL UNIQUE,
    game         TEXT    NOT NULL,
    container_id TEXT    NOT NULL DEFAULT '', -- empty until the container is created (step 6d)
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at   TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- Ports a server publishes on the host. The primary key stops two
-- servers from claiming the same host port and protocol.
CREATE TABLE server_ports (
    server_id      INTEGER NOT NULL REFERENCES servers (id) ON DELETE CASCADE,
    host_port      INTEGER NOT NULL CHECK (host_port BETWEEN 1 AND 65535),
    container_port INTEGER NOT NULL CHECK (container_port BETWEEN 1 AND 65535),
    protocol       TEXT    NOT NULL CHECK (protocol IN ('tcp', 'udp')),
    PRIMARY KEY (host_port, protocol)
);

CREATE INDEX server_ports_server_id ON server_ports (server_id);