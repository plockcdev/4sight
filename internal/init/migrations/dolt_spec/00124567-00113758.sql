-- 4sight-schema: dolt_spec.md
-- 4sight-schema-change: ch-260
-- 4sight-schema-crc32: a0ea55e6
-- 4sight-schema-sha256: 733ff4d7e6903b7db1f3287ec62283032d63a940609ffbf3bf883ca1ad21e0d0
CREATE TABLE spec.migration_targets (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  change_id CHAR(6) NOT NULL,
  database_type VARCHAR(32) NOT NULL,
  database_name VARCHAR(64) NOT NULL,
  migration_id CHAR(8) NOT NULL,
  UNIQUE KEY migration_targets_change_database_uniq (change_id, database_type, database_name),
  CONSTRAINT fk_migration_targets_change_id FOREIGN KEY (change_id) REFERENCES spec.changes (id)
);
