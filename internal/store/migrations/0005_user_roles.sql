-- Every user gets a role (see service/permissions.go for what each allows).
-- Accounts made before roles existed were created by the machine's owner
-- with the CLI: the oldest becomes the Admiral (owner), the rest Captains.
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'VISITOR';
UPDATE users SET role = 'CAPTAIN';
UPDATE users SET role = 'ADMIRAL' WHERE id = (SELECT MIN(id) FROM users);

-- At most one Admiral per install. A partial index only covers rows that
-- match its WHERE, so only ADMIRAL values have to be unique.
CREATE UNIQUE INDEX users_one_admiral ON users (role) WHERE role = 'ADMIRAL';