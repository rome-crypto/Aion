BEGIN;
SELECT pg_advisory_xact_lock(19001);
SELECT NOT EXISTS(SELECT FROM ingestion.migrations WHERE version=2) AS apply \gset
\if :apply
ALTER TABLE ingestion.accounts ADD COLUMN revision uuid NOT NULL DEFAULT gen_random_uuid();
CREATE TABLE ingestion.account_deletions (
    account_id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    deleted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON ingestion.account_deletions(workspace_id, deleted_at);

-- Keep DELETE and ledger writes out of the service login. The definer is
-- a non-login role with no membership in the runtime or admin roles.
CREATE ROLE aion_eraser NOLOGIN;
GRANT USAGE, CREATE ON SCHEMA ingestion TO aion_eraser;
GRANT SELECT, DELETE, UPDATE(revision) ON ingestion.accounts TO aion_eraser;
GRANT SELECT(account,state) ON ingestion.jobs TO aion_eraser;
GRANT INSERT ON ingestion.account_deletions TO aion_eraser;
CREATE FUNCTION ingestion.erase_account(ws uuid, name text, expected uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
DECLARE
    target uuid;
    current_revision uuid;
BEGIN
    -- Start() locks this same row and rotates revision before adding a job.
    SELECT id, revision INTO target, current_revision FROM ingestion.accounts
    WHERE workspace_id=ws AND source='chatgpt' AND alias=name FOR UPDATE;
    IF NOT FOUND THEN RETURN 'missing'; END IF;
    IF EXISTS (SELECT FROM ingestion.jobs WHERE account=target AND state='running') THEN
        RETURN 'busy';
    END IF;
    IF expected IS DISTINCT FROM current_revision THEN RETURN 'stale'; END IF;
    INSERT INTO ingestion.account_deletions(account_id,workspace_id) VALUES(target,ws);
    DELETE FROM ingestion.accounts WHERE id=target;
    RETURN 'deleted';
END;
$$;
ALTER FUNCTION ingestion.erase_account(uuid,text,uuid) OWNER TO aion_eraser;
REVOKE CREATE ON SCHEMA ingestion FROM aion_eraser;
REVOKE ALL ON FUNCTION ingestion.erase_account(uuid,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION ingestion.erase_account(uuid,text,uuid) TO aion_ingestion;
INSERT INTO ingestion.migrations VALUES(2);
\endif
COMMIT;
