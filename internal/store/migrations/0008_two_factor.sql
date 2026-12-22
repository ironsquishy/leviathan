-- Two-factor login. A row with confirmed_at NULL is a setup that was
-- started but not finished, so 2FA is still off for that user.
CREATE TABLE user_totp (
    user_id      INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    secret       BLOB    NOT NULL, -- encrypted with data/secret.key
    confirmed_at TEXT,
    last_step    INTEGER NOT NULL DEFAULT 0 -- last code used, so none works twice
);

-- One-time codes for when the phone is lost. Only hashes are stored.
CREATE TABLE recovery_codes (
    user_id   INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code_hash TEXT    NOT NULL,
    PRIMARY KEY (user_id, code_hash)
);