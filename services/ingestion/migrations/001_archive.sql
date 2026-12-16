BEGIN;
SELECT pg_advisory_xact_lock(19001);
CREATE SCHEMA IF NOT EXISTS ingestion;
CREATE TABLE IF NOT EXISTS ingestion.migrations(version integer PRIMARY KEY);
SELECT NOT EXISTS(SELECT FROM ingestion.migrations WHERE version=1) AS apply \gset
\if :apply
\getenv pass ARCHIVE_PASSWORD
CREATE ROLE aion_ingestion LOGIN PASSWORD :'pass';
REVOKE ALL ON SCHEMA public FROM PUBLIC;
REVOKE CREATE,TEMPORARY ON DATABASE aion FROM PUBLIC;
GRANT USAGE ON SCHEMA ingestion TO aion_ingestion;
SET LOCAL search_path=ingestion,pg_catalog;
CREATE TABLE accounts(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), workspace_id uuid NOT NULL,
 source text NOT NULL CHECK(source='chatgpt'), alias text NOT NULL,
 UNIQUE(workspace_id,source,alias));
CREATE TABLE jobs(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), account uuid NOT NULL REFERENCES accounts ON DELETE CASCADE,
 correlation uuid NOT NULL, started timestamptz NOT NULL DEFAULT now(), finished timestamptz,
 state text NOT NULL CHECK(state IN ('running','completed','failed')), report jsonb);
CREATE INDEX ON jobs(account,started);
CREATE TABLE conversations(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), account uuid NOT NULL REFERENCES accounts ON DELETE CASCADE,
 external_id text NOT NULL, title text NOT NULL, raw bytea NOT NULL, UNIQUE(account,external_id));
CREATE TABLE messages(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), conversation uuid NOT NULL REFERENCES conversations ON DELETE CASCADE,
 node text NOT NULL, parent text, external_id text, role text NOT NULL, body text NOT NULL,
 created double precision, digest bytea NOT NULL, UNIQUE(conversation,node),
 FOREIGN KEY(conversation,parent) REFERENCES messages(conversation,node) DEFERRABLE INITIALLY DEFERRED,
 document tsvector GENERATED ALWAYS AS (to_tsvector('english',body)||to_tsvector('russian',body)) STORED);
CREATE INDEX ON messages USING gin(document);
CREATE TABLE versions(
 message uuid NOT NULL REFERENCES messages ON DELETE CASCADE, digest bytea NOT NULL,
 observed timestamptz NOT NULL DEFAULT now(), raw bytea NOT NULL, PRIMARY KEY(message,digest));
GRANT SELECT, INSERT, UPDATE ON accounts, jobs, conversations, messages, versions TO aion_ingestion;
INSERT INTO migrations VALUES(1);
\endif
COMMIT;
