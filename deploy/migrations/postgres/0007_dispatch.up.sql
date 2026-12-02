CREATE TABLE sf_dispatch_rule (
 id BIGSERIAL PRIMARY KEY,
 name TEXT NOT NULL,
 enabled BOOLEAN NOT NULL DEFAULT FALSE,
 sort_order BIGINT NOT NULL DEFAULT 0,
 rule_type TEXT NOT NULL DEFAULT 'event',
 config TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sf_dispatch_rule_order ON sf_dispatch_rule(sort_order, id);
CREATE TABLE sf_dispatch_record (
 id BIGSERIAL PRIMARY KEY,
 rule_id BIGINT NOT NULL,
 dedup_key TEXT NOT NULL,
 request_key TEXT NOT NULL,
 actor_kind TEXT NOT NULL,
 actor_id BIGINT NOT NULL,
 actor_user_id BIGINT NOT NULL,
 device_id BIGINT NOT NULL,
 ticket_id TEXT NOT NULL DEFAULT '',
 ticket_number TEXT NOT NULL DEFAULT '',
 ticket_url TEXT NOT NULL DEFAULT '',
 change_id BIGINT NOT NULL DEFAULT 0,
 source_change_id BIGINT NOT NULL DEFAULT 0,
 event_status TEXT NOT NULL DEFAULT '',
 result TEXT NOT NULL DEFAULT 'pending',
 enrichment_error TEXT NOT NULL DEFAULT '',
 failure_code TEXT NOT NULL DEFAULT '',
 suppressed_count BIGINT NOT NULL DEFAULT 0,
 window_started_at TIMESTAMPTZ NOT NULL,
 suppressed_until TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL,
 UNIQUE (rule_id, request_key)
);
CREATE INDEX sf_dispatch_record_dedup_time ON sf_dispatch_record(rule_id, dedup_key, created_at);
CREATE INDEX sf_dispatch_record_request_key ON sf_dispatch_record(request_key);
CREATE INDEX sf_dispatch_record_source_change ON sf_dispatch_record(source_change_id, id);
ALTER TABLE sf_change ADD COLUMN dispatch_pending BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX sf_change_dispatch_pending ON sf_change(dispatch_pending, id);
