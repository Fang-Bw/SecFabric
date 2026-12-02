DROP INDEX sf_change_dispatch_pending;
ALTER TABLE sf_change DROP COLUMN dispatch_pending;
DROP TABLE sf_dispatch_record;
DROP TABLE sf_dispatch_rule;
