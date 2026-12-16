"""Synthetic archive recovery checks, invoked by make backup-integration."""

import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess


def command(*args, expected_error=None, **kwargs):
    result = subprocess.run(args, text=True, capture_output=True, timeout=90, **kwargs)
    if expected_error is None:
        assert result.returncode == 0, (args[0], result.stderr)
    else:
        assert result.returncode and expected_error in result.stderr, result.stderr
        assert not result.stdout
    return result.stdout.strip()


class Drill:
    def __init__(self, folder):
        self.ledger = Path(os.environ["AION_LEDGER_DIR"])
        self.source = os.environ["AION_TEST_CONTAINER"]
        self.repo = folder / "restic"
        self.key = folder / "password"
        self.key.write_text(secrets.token_hex(32) + "\n")
        self.key.chmod(0o600)
        command("restic", "-r", self.repo, "--password-file", self.key, "init")
        self.old_state = (self.ledger / "state.json").read_bytes()
        old_job, _ = self.stage_task("one")
        self.old_snapshot = self.maintenance("backup", self.source)
        self.complete_task(old_job)

    def complete_task(self, job):
        self.query(self.source, f"""
            BEGIN;
            UPDATE ingestion.jobs SET state='completed' WHERE id='{job}';
            DELETE FROM ingestion.import_tasks WHERE job='{job}';
            COMMIT;
        """)

    def query(self, container, statement):
        return command("docker", "exec", "-i", container, "psql", "-XqAt",
                       "-v", "ON_ERROR_STOP=1", "-U", "postgres", "aion", input=statement)

    def stage_task(self, alias):
        result = self.query(self.source, f"""
            WITH new_job AS (
                INSERT INTO ingestion.jobs(account,correlation,state,background)
                SELECT id,gen_random_uuid(),'running',true FROM ingestion.accounts
                WHERE alias='{alias}' AND workspace_id='{os.environ["WORKSPACE"]}' RETURNING id
            ), staged AS (
                INSERT INTO ingestion.import_tasks(job,input,zipped,connector_version,published_at,started,attempts)
                SELECT id,convert_to('[]','UTF8'),false,1,now(),true,1 FROM new_job RETURNING job,generation
            )
            SELECT job,generation FROM staged;
        """)
        return result.split("|")

    def maintenance(self, action, arg, *, ledger=None, repo=None, key=None, expected_error=None):
        args = ["python3", "scripts/archive-backup.py", "--ledger", ledger or self.ledger, action, arg]
        if action in ("backup", "restore"):
            args += ["--repo", repo or self.repo, "--password-file", key or self.key]
        return command(*args, expected_error=expected_error)

    def verify_restore(self, snapshot, account, conversation, job, replacement=None, staged_task=None):
        container = self.maintenance("restore", snapshot)
        try:
            inspect = json.loads(command("docker", "inspect", container))[0]
            assert inspect["HostConfig"]["NetworkMode"] == "none"
            assert not inspect["HostConfig"]["PortBindings"]
            query = f"""
                SELECT count(*) FROM ingestion.accounts WHERE id='{account}';
                SELECT count(*) FROM ingestion.conversations WHERE id='{conversation}';
                SELECT count(*) FROM ingestion.messages WHERE conversation='{conversation}';
                SELECT count(*) FROM ingestion.jobs WHERE id='{job}';
                SELECT count(*) FROM ingestion.account_deletions WHERE account_id='{account}';
                SELECT rolcanlogin FROM pg_roles WHERE rolname='aion_ingestion';
                SELECT a.alias FROM ingestion.accounts a
                    JOIN ingestion.conversations c ON c.account=a.id
                    JOIN ingestion.messages m ON m.conversation=c.id
                    JOIN ingestion.versions v ON v.message=m.id
                    WHERE m.document @@ plainto_tsquery('english','running') ORDER BY a.alias;
                SELECT count(*) FROM ingestion.accounts WHERE alias='one';
            """
            expected = ["0", "0", "0", "0", "1", "f", "two", "0"]
            if replacement:
                expected.insert(6, "one")
                expected[-1] = "1"
                query += f"SELECT alias FROM ingestion.accounts WHERE id='{replacement}';"
                expected.append("one")
            output = self.query(container, query)
            assert output.splitlines() == expected, output
            assert self.query(container, "SELECT count(*) FROM ingestion.import_tasks") == str(int(staged_task is not None))
            if staged_task:
                task, previous_generation = staged_task
                reset = self.query(container, f"""
                    SELECT published_at IS NULL,NOT started,generation<>'{previous_generation}',
                           attempts,convert_from(input,'UTF8')
                    FROM ingestion.import_tasks WHERE job='{task}';
                """)
                assert reset == "t|t|t|1|[]", reset
            self.maintenance("repair-ledger", container, expected_error="cannot reconcile")
        finally:
            command("docker", "stop", container)

    def verify(self, account, conversation, job, replacement):
        state_file = self.ledger / "state.json"
        current = json.loads(state_file.read_bytes())
        assert account in current["deletions"] and current["pending"] is False
        staged_task = self.stage_task("two")
        new_snapshot = self.maintenance("backup", self.source)
        self.complete_task(staged_task[0])
        command("restic", "-r", self.repo, "--password-file", self.key, "check", "--read-data")
        for _ in range(2):
            self.verify_restore(self.old_snapshot, account, conversation, job)
        self.verify_restore(new_snapshot, account, conversation, job, replacement, staged_task)

        containers = ("docker", "ps", "-aq", "--no-trunc", "--filter",
                      "label=org.aion.archive.quarantine=true")
        before = command(*containers)
        # Simulate a crash after the database commit, before publication of the new ledger.
        state_file.write_text(json.dumps({**json.loads(self.old_state), "pending": True}))
        self.maintenance("restore", self.old_snapshot, expected_error="needs reconciliation")
        self.maintenance("repair-ledger", self.source)
        assert json.loads(state_file.read_bytes()) == current

        stale = self.repo.parent / "stale-ledger"
        stale.mkdir(mode=0o700)
        (stale / "lock").touch()
        self.maintenance("restore", self.old_snapshot, ledger=stale, expected_error="FileNotFoundError")
        (stale / "state.json").write_bytes(self.old_state)
        self.maintenance("restore", new_snapshot, ledger=stale, expected_error="older than the snapshot")
        wrong_key = self.repo.parent / "wrong-password"
        wrong_key.write_text(secrets.token_hex(32))
        wrong_key.chmod(0o600)
        self.maintenance("restore", self.old_snapshot, key=wrong_key, expected_error="snapshot read")

        damaged = self.repo.parent / "damaged-repo"
        shutil.copytree(self.repo, damaged)
        for pack in (damaged / "data").glob("*/*"):
            pack.chmod(0o600)
            pack.write_bytes(b"synthetic corruption")
        self.maintenance("restore", self.old_snapshot, repo=damaged, expected_error="snapshot read")
        assert set(command(*containers).splitlines()) == set(before.splitlines())
        print("Restic recovery drill passed")
