BEGIN;
SELECT pg_advisory_xact_lock(19001);
SELECT NOT EXISTS(SELECT FROM ingestion.migrations WHERE version=3) AS apply \gset
\if :apply
CREATE TABLE ingestion.archive_identity (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL DEFAULT gen_random_uuid()
);
INSERT INTO ingestion.archive_identity DEFAULT VALUES;

-- One canonical representation for the service and the offline tools.
CREATE VIEW ingestion.backup_checkpoint AS
SELECT jsonb_build_object(
    'lineage', id,
    'deletions', COALESCE((
        SELECT jsonb_object_agg(account_id, jsonb_build_object(
            'workspace_id', workspace_id,
            'deleted_at', to_char(deleted_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')))
        FROM ingestion.account_deletions
    ), '{}'::jsonb)
) AS state FROM ingestion.archive_identity;
GRANT SELECT ON ingestion.backup_checkpoint TO aion_ingestion;

-- Disable erasure by binaries that do not fence the independent checkpoint.
ALTER FUNCTION ingestion.erase_account(uuid,text,uuid) RENAME TO erase_guarded_account;
INSERT INTO ingestion.migrations VALUES(3);
\endif
COMMIT;
