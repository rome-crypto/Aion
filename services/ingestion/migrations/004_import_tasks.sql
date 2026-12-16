BEGIN;
SELECT pg_advisory_xact_lock(19001);
SELECT NOT EXISTS(SELECT FROM ingestion.migrations WHERE version=4) AS apply \gset
\if :apply
CREATE UNIQUE INDEX one_active_import_per_account ON ingestion.jobs(account) WHERE state='running';
ALTER TABLE ingestion.jobs ADD COLUMN background boolean NOT NULL DEFAULT false;
CREATE TABLE ingestion.import_tasks (
    job uuid PRIMARY KEY REFERENCES ingestion.jobs ON DELETE CASCADE,
    generation uuid NOT NULL DEFAULT gen_random_uuid(),
    connector_version integer NOT NULL,
    zipped boolean NOT NULL,
    input bytea NOT NULL CHECK (octet_length(input)<=67108864),
    digest bytea GENERATED ALWAYS AS (sha256(input)) STORED,
    published_at timestamptz,
    started boolean NOT NULL DEFAULT false,
    attempts integer NOT NULL DEFAULT 0,
    available_at timestamptz NOT NULL DEFAULT now()
);
GRANT SELECT, INSERT, DELETE ON ingestion.import_tasks TO aion_ingestion;
GRANT UPDATE(generation,published_at,started,attempts,available_at) ON ingestion.import_tasks TO aion_ingestion;
INSERT INTO ingestion.migrations VALUES(4);
\endif
COMMIT;
