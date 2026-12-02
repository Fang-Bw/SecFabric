CREATE TABLE sf_saved_query (
 id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
 owner_id INTEGER NOT NULL REFERENCES sf_user(id) ON DELETE CASCADE,
 name TEXT NOT NULL,
 shared BOOLEAN NOT NULL DEFAULT FALSE,
 spec TEXT NOT NULL,
 created_at DATETIME NOT NULL,
 updated_at DATETIME NOT NULL
);
CREATE INDEX sf_saved_query_owner ON sf_saved_query(owner_id);
CREATE TABLE sf_query_history (
 id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
 owner_id INTEGER NOT NULL REFERENCES sf_user(id) ON DELETE CASCADE,
 spec TEXT NOT NULL,
 created_at DATETIME NOT NULL
);
CREATE INDEX sf_query_history_owner ON sf_query_history(owner_id, id);
