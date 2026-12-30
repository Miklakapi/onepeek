-- The only account. The first visit sets its password, empty means there is none yet.
CREATE TABLE IF NOT EXISTS account (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    password_hash BLOB    NOT NULL
);

INSERT OR IGNORE INTO account VALUES (1, x'');
