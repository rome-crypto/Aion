#!/usr/bin/env python3
"""Restic backup and quarantined recovery for the dedicated Archive database."""

import argparse
from contextlib import contextmanager
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
import time
import uuid


class BackupError(Exception):
    pass


def run(stage, command, **kwargs):
    result = subprocess.run(command, stderr=subprocess.DEVNULL, check=False, **kwargs)
    if result.returncode:
        raise BackupError(f"{stage} failed (exit {result.returncode})")
    return result.stdout


def psql(container, statement):
    return run("PostgreSQL maintenance", [
        "docker", "exec", "-i", container, "psql", "-XqAt", "-v",
        "ON_ERROR_STOP=1", "-U", "postgres", "aion",
    ], input=statement.encode(), stdout=subprocess.PIPE)


def database_state(container):
    # A crashed erasure process may have released flock before PostgreSQL rolled back.
    # Take the transaction lock in a separate statement before reading the view.
    return parse_state(psql(container, """
        BEGIN;
        DO $$ BEGIN PERFORM pg_advisory_xact_lock(19003); END $$;
        SELECT state FROM ingestion.backup_checkpoint;
        COMMIT;
    """), database=True)


def parse_state(raw, *, database=False):
    state = json.loads(raw)
    fields = {"lineage", "deletions"}
    if not database:
        fields.add("pending")
    if not isinstance(state, dict) or set(state) != fields:
        raise BackupError("invalid deletion ledger")
    if not database and type(state["pending"]) is not bool:
        raise BackupError("invalid deletion ledger status")
    if str(uuid.UUID(state["lineage"])) != state["lineage"] or not isinstance(state["deletions"], dict):
        raise BackupError("invalid deletion ledger identity")
    for account, deletion in state["deletions"].items():
        if (str(uuid.UUID(account)) != account
                or set(deletion) != {"workspace_id", "deleted_at"}
                or str(uuid.UUID(deletion["workspace_id"])) != deletion["workspace_id"]
                or not re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{6}Z",
                                    deletion["deleted_at"])):
            raise BackupError("invalid deletion ledger entry")
    return state


def covers(current, previous):
    return current["lineage"] == previous["lineage"] and all(
        current["deletions"].get(account) == deletion
        for account, deletion in previous["deletions"].items()
    )


@contextmanager
def locked_ledger(directory, initialize):
    if not directory.is_absolute() or directory.stat().st_mode & 0o077:
        raise BackupError("ledger must be an absolute private directory (mode 0700)")
    flags = os.O_RDWR | (os.O_CREAT if initialize else 0)
    with os.fdopen(os.open(directory / "lock", flags, 0o600), "rb+") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield directory / "state.json"


def publish(path, state):
    with tempfile.NamedTemporaryFile(dir=path.parent, prefix=".state-", delete=False) as file:
        temporary = Path(file.name)
        try:
            file.write(json.dumps({**state, "pending": False}).encode())
            file.flush()
            os.fsync(file.fileno())
            os.replace(temporary, path)
            directory = os.open(path.parent, os.O_DIRECTORY)
            try:
                os.fsync(directory)
            finally:
                os.close(directory)
        finally:
            temporary.unlink(missing_ok=True)


def restic_command(args):
    repo, key, ledger = (path.resolve() for path in (args.repo, args.password_file, args.ledger))
    if (repo.is_relative_to(ledger) or ledger.is_relative_to(repo) or key.is_relative_to(repo)
            or key.is_relative_to(ledger) or key.stat().st_mode & 0o077):
        raise BackupError("use separate repository, ledger and private password file paths")
    return ["restic", "--no-cache", "-r", str(repo), "--password-file", str(key)]


def backup(args, restic, state):
    actual = database_state(args.source)
    if not covers(state, actual) or not covers(actual, state):
        raise BackupError("source and independent ledger differ")
    output = run("Restic backup", restic + [
        "--json", "backup", "--stdin-from-command", "--stdin-filename", "archive.dump",
        "--tag", "aion-archive", "--", "docker", "exec", args.source,
        "pg_dump", "--format=custom", "--schema=ingestion", "-U", "postgres", "aion",
    ], stdout=subprocess.PIPE)
    for line in output.splitlines():
        event = json.loads(line)
        if event.get("message_type") == "summary" and event.get("snapshot_id"):
            print(event["snapshot_id"])
            return
    raise BackupError("Restic returned no snapshot ID")


def replay(container, state):
    # UUIDs and timestamps were validated before interpolation into COPY data.
    rows = "".join(f"{account}\t{entry['workspace_id']}\t{entry['deleted_at']}\n"
                   for account, entry in state["deletions"].items())
    psql(container, r"""
        BEGIN;
        CREATE TEMP TABLE replay (LIKE ingestion.account_deletions INCLUDING ALL);
        COPY replay(account_id,workspace_id,deleted_at) FROM STDIN;
""" + rows + r"""\.
        DO $$
        BEGIN
            IF EXISTS (SELECT * FROM ingestion.account_deletions EXCEPT SELECT * FROM replay)
                OR EXISTS (SELECT FROM ingestion.accounts a JOIN replay r ON r.account_id=a.id
                           WHERE r.workspace_id<>a.workspace_id) THEN
                RAISE EXCEPTION 'inconsistent ledger';
            END IF;
        END $$;
        DELETE FROM ingestion.accounts a USING replay r WHERE a.id=r.account_id;
        INSERT INTO ingestion.account_deletions SELECT * FROM replay ON CONFLICT DO NOTHING;
        DO $$
        BEGIN
            IF EXISTS (SELECT FROM ingestion.accounts a JOIN replay r ON r.account_id=a.id) THEN
                RAISE EXCEPTION 'account survived deletion replay';
            END IF;
        END $$;
        COMMIT;
    """)


def restore(args, restic, state):
    if not re.fullmatch(r"[0-9a-f]{64}", args.snapshot):
        raise BackupError("provide a full Restic snapshot ID")
    container = run("quarantine creation", [
        "docker", "run", "--rm", "-d", "--network", "none",
        "--label", "org.aion.archive.quarantine=true",
        "--log-driver", "none",
        "--tmpfs", "/var/lib/postgresql/data",
        "-e", "POSTGRES_DB=aion", "-e", "POSTGRES_PASSWORD", "postgres:17",
        "-c", "log_min_error_statement=panic", "-c", "log_parameter_max_length_on_error=0",
    ], env={**os.environ, "POSTGRES_PASSWORD": secrets.token_hex(32)}, stdout=subprocess.PIPE).decode().strip()
    verified = False
    try:
        for _ in range(120):
            ready = subprocess.run([
                "docker", "exec", container, "pg_isready", "-h", "127.0.0.1",
                "-U", "postgres", "-d", "aion",
            ], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            if not ready.returncode:
                break
            time.sleep(0.25)
        else:
            raise BackupError("quarantine did not start")
        # Preserve ownership and grants from pg_dump; never import cluster credentials.
        psql(container, """
            CREATE ROLE aion_ingestion NOLOGIN;
            CREATE ROLE aion_eraser NOLOGIN;
            REVOKE ALL ON SCHEMA public FROM PUBLIC;
            REVOKE CREATE,TEMPORARY ON DATABASE aion FROM PUBLIC;
        """)
        with subprocess.Popen(restic + ["dump", args.snapshot, "archive.dump"],
                              stdout=subprocess.PIPE, stderr=subprocess.DEVNULL) as stream:
            with stream.stdout:
                restored = subprocess.run([
                    "docker", "exec", "-i", container, "pg_restore", "--single-transaction",
                    "--exit-on-error", "-U", "postgres", "-d", "aion",
                ], stdin=stream.stdout, stderr=subprocess.DEVNULL)
            if stream.wait() or restored.returncode:
                raise BackupError("snapshot read or PostgreSQL restore failed")
        archived = database_state(container)
        if not covers(state, archived):
            raise BackupError("wrong lineage or ledger older than the snapshot")
        replay(container, state)
        actual = database_state(container)
        if not covers(state, actual) or not covers(actual, state):
            raise BackupError("deletion replay verification failed")
        # A recovered copy must never act as the authoritative source of repair
        # for the original lineage, even when it contains all known tombstones.
        psql(container, """
            BEGIN;
            UPDATE ingestion.archive_identity SET id=gen_random_uuid();
            DO $$ BEGIN
                IF to_regclass('ingestion.import_tasks') IS NOT NULL THEN
                    UPDATE ingestion.import_tasks SET generation=gen_random_uuid(),published_at=NULL,
                        started=false,available_at=now();
                END IF;
            END $$;
            COMMIT;
        """)
        print(container, flush=True)
        verified = True
    finally:
        if not verified:
            run("quarantine cleanup", ["docker", "stop", container], stdout=subprocess.DEVNULL)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ledger", required=True, type=Path)
    commands = parser.add_subparsers(dest="action", required=True)
    for action in ("init-ledger", "repair-ledger", "backup", "restore"):
        command = commands.add_parser(action)
        if action != "restore":
            command.add_argument("source", help="authoritative PostgreSQL container ID or name")
        else:
            command.add_argument("snapshot")
        if action in ("backup", "restore"):
            command.add_argument("--repo", required=True, type=Path)
            command.add_argument("--password-file", required=True, type=Path)
    args = parser.parse_args()
    # Prevent a positional container name from being interpreted as a Docker option.
    if hasattr(args, "source") and not re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9_.-]*", args.source):
        parser.error("invalid PostgreSQL container name")
    os.umask(0o077)
    with locked_ledger(args.ledger, args.action == "init-ledger") as path:
        if args.action == "init-ledger":
            if path.exists():
                raise BackupError("ledger already initialized")
            publish(path, database_state(args.source))
            return
        state = parse_state(path.read_bytes())
        if args.action == "repair-ledger":
            actual = database_state(args.source)
            if not covers(actual, state) or (not state["pending"] and not covers(state, actual)):
                raise BackupError("source cannot reconcile the independent ledger")
            publish(path, actual)
            return
        if state["pending"]:
            raise BackupError("deletion ledger needs reconciliation with the original database")
        restic = restic_command(args)
        if args.action == "backup":
            backup(args, restic, state)
        else:
            restore(args, restic, state)


if __name__ == "__main__":
    try:
        main()
    except BackupError as error:
        raise SystemExit(f"Archive maintenance: {error}") from None
    except (OSError, ValueError, TypeError, AttributeError) as error:
        # Avoid emitting credentials, repository paths or ledger data in exception text.
        raise SystemExit(f"Archive maintenance: {type(error).__name__}") from None
