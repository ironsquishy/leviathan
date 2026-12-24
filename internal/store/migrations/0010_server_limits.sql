-- The most a game server may use of the machine. 0 means no limit.
ALTER TABLE servers ADD COLUMN memory_mb INTEGER NOT NULL DEFAULT 0;
ALTER TABLE servers ADD COLUMN cpu_cores REAL NOT NULL DEFAULT 0;