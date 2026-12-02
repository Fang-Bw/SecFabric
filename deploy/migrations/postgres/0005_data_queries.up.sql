CREATE TABLE sf_saved_query (
 id BIGSERIAL PRIMARY KEY,
 owner_id BIGINT NOT NULL REFERENCES sf_user(id) ON DELETE CASCADE,
 name TEXT NOT NULL,
 shared BOOLEAN NOT NULL DEFAULT FALSE,
 spec TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sf_saved_query_owner ON sf_saved_query(owner_id);
CREATE TABLE sf_query_history (
 id BIGSERIAL PRIMARY KEY,
 owner_id BIGINT NOT NULL REFERENCES sf_user(id) ON DELETE CASCADE,
 spec TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sf_query_history_owner ON sf_query_history(owner_id, id);
