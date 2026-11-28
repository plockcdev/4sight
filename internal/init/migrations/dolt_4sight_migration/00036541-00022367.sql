-- 4sight-schema: dolt_4sight_migration.md
-- 4sight-schema-change: ch-260
-- 4sight-schema-crc32: 101ad352
-- 4sight-schema-sha256: b8675d70c149bf46559f8741208ca1df18f47882ecc8e2e52c5031b637dff301
-- Legacy writers must remain able to record migrations during the transition.
-- Backfill and enforce NOT NULL after validating all recorded SQL digests.
ALTER TABLE 4sight_migration.4sight_migration ADD COLUMN sha256 CHAR(64) NULL;
ALTER TABLE 4sight_migration.spec ADD COLUMN sha256 CHAR(64) NULL;
