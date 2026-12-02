ALTER TABLE sf_change ADD COLUMN dispatch_generated BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX sf_change_rate_source ON sf_change(requester_kind, requester_id, capability, dispatch_generated, created_at);
