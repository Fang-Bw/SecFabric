CREATE TABLE sf_package (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    display_name JSONB NOT NULL DEFAULT '{}'::jsonb,
    vendor TEXT NOT NULL DEFAULT '',
    product TEXT NOT NULL DEFAULT '',
    device_types JSONB NOT NULL DEFAULT '[]'::jsonb,
    license TEXT NOT NULL DEFAULT '',
    redistributable BOOLEAN NOT NULL DEFAULT FALSE,
    source JSONB NOT NULL DEFAULT '{}'::jsonb,
    digest TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')) DEFAULT 'active',
    spec JSONB NOT NULL DEFAULT '{}'::jsonb,
    test_report JSONB NOT NULL DEFAULT '{}'::jsonb,
    imported_by BIGINT NOT NULL DEFAULT 0,
    imported_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (name, version)
);
CREATE INDEX sf_package_vendor_idx ON sf_package(vendor);
CREATE TABLE sf_package_operation (
    package_id BIGINT NOT NULL REFERENCES sf_package(id) ON DELETE CASCADE,
    op_id TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('readonly', 'mutation')),
    risk TEXT NOT NULL CHECK (risk IN ('L0', 'L1', 'L2')),
    title JSONB NOT NULL DEFAULT '{}'::jsonb,
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    PRIMARY KEY (package_id, op_id)
);
CREATE TABLE sf_package_binding (
    package_id BIGINT NOT NULL REFERENCES sf_package(id) ON DELETE CASCADE,
    capability TEXT NOT NULL,
    risk TEXT NOT NULL CHECK (risk IN ('L0', 'L1', 'L2')),
    has_verify BOOLEAN NOT NULL DEFAULT FALSE,
    has_rollback BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (package_id, capability)
);
CREATE INDEX sf_package_binding_capability_idx ON sf_package_binding(capability);
CREATE TABLE sf_device (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    package_name TEXT NOT NULL,
    package_version TEXT NOT NULL,
    labels JSONB NOT NULL DEFAULT '{}'::jsonb,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    secret_cipher BYTEA NOT NULL,
    secret_key_id TEXT NOT NULL,
    health_status TEXT NOT NULL CHECK (health_status IN ('healthy', 'degraded', 'down', 'unknown')) DEFAULT 'unknown',
    health_message TEXT NOT NULL DEFAULT '',
    product_version TEXT NOT NULL DEFAULT '',
    last_checked_at TIMESTAMPTZ,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (package_name, package_version) REFERENCES sf_package(name, version) ON DELETE RESTRICT
);
CREATE INDEX sf_device_package_idx ON sf_device(package_name, package_version);
CREATE INDEX sf_device_health_idx ON sf_device(health_status);
