ALTER TABLE sf_package ADD COLUMN storage_version INTEGER NOT NULL CHECK (storage_version >= 0) DEFAULT 0;
