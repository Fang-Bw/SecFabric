CREATE TABLE sf_protected_target (
    id BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('ip','cidr','domain')),
    value TEXT NOT NULL,
    reason TEXT NOT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (kind, value)
);
CREATE TABLE sf_change (
    id BIGSERIAL PRIMARY KEY,
    capability TEXT NOT NULL,
    input TEXT NOT NULL DEFAULT '{}',
    selector TEXT NOT NULL DEFAULT '{}',
    reason TEXT NOT NULL,
    risk TEXT NOT NULL CHECK (risk IN ('L1','L2')),
    status TEXT NOT NULL,
    requester_kind TEXT NOT NULL,
    requester_id BIGINT NOT NULL,
    requester_user_id BIGINT NOT NULL,
    requester_name TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    approvals_required BIGINT NOT NULL,
    approved_by TEXT NOT NULL DEFAULT '',
    expire_at TIMESTAMPTZ,
    drift BOOLEAN NOT NULL DEFAULT FALSE,
    plan TEXT NOT NULL DEFAULT '{}',
    timeline TEXT NOT NULL DEFAULT '[]',
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMPTZ
);
CREATE INDEX sf_change_idempotency_idx ON sf_change(requester_kind, requester_id, idempotency_key, created_at);
CREATE INDEX sf_change_expire_idx ON sf_change(status, expire_at);
CREATE TABLE sf_change_target (
    id BIGSERIAL PRIMARY KEY,
    change_id BIGINT NOT NULL REFERENCES sf_change(id) ON DELETE RESTRICT,
    device_id BIGINT NOT NULL REFERENCES sf_device(id) ON DELETE RESTRICT,
    device_name TEXT NOT NULL,
    package_name TEXT NOT NULL,
    package_version TEXT NOT NULL,
    device_revision TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'planned',
    steps TEXT NOT NULL DEFAULT '[]',
    before TEXT NOT NULL DEFAULT '{}',
    after TEXT NOT NULL DEFAULT '{}',
    rollback_steps TEXT NOT NULL DEFAULT '[]',
    cap_input TEXT NOT NULL DEFAULT '{}',
    apply_steps TEXT NOT NULL DEFAULT '{}',
    rollback_results TEXT NOT NULL DEFAULT '{}',
    error TEXT NOT NULL DEFAULT '',
    attempts BIGINT NOT NULL DEFAULT 0,
    drift BOOLEAN NOT NULL DEFAULT FALSE,
    applied BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (change_id, device_id),
    FOREIGN KEY (package_name, package_version) REFERENCES sf_package(name, version) ON DELETE RESTRICT
);
CREATE TABLE sf_approval (
    id BIGSERIAL PRIMARY KEY,
    change_id BIGINT NOT NULL REFERENCES sf_change(id) ON DELETE RESTRICT,
    approver_id BIGINT NOT NULL REFERENCES sf_user(id) ON DELETE RESTRICT,
    decision TEXT NOT NULL CHECK (decision IN ('approve','reject')),
    comment TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (change_id, approver_id)
);
CREATE TABLE sf_webhook (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    events TEXT NOT NULL DEFAULT '[]',
    secret_cipher BYTEA NOT NULL,
    secret_key_id TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE sf_webhook_delivery (
    id BIGSERIAL PRIMARY KEY,
    webhook_id BIGINT NOT NULL REFERENCES sf_webhook(id) ON DELETE CASCADE,
    event TEXT NOT NULL,
    payload TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    status_code BIGINT NOT NULL DEFAULT 0,
    attempts BIGINT NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX sf_webhook_delivery_due_idx ON sf_webhook_delivery(status, next_attempt_at);
