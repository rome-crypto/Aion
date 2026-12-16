"""Verify durable background imports with disposable PostgreSQL and RabbitMQ."""

from contextlib import contextmanager
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid
import zipfile

from archive import api, cli, node, running, sql


def fixture(name):
    return dict(id=name, title="Synthetic background import", mapping={
        "root": node(None, "canarySyntheticJob")
    })


def rabbit(*args):
    return subprocess.check_output([
        "docker", "exec", os.environ["AION_TEST_BROKER"], "rabbitmqctl", "-q", *args,
    ], text=True, timeout=30)


def wait_for(job, condition):
    deadline = time.monotonic() + 25
    while True:
        current = cli("report", job)
        if condition(current):
            return current
        assert time.monotonic() < deadline, current
        time.sleep(0.1)


@contextmanager
def hold_resume_lock():
    with subprocess.Popen([
        "docker", "exec", "-i", os.environ["AION_TEST_CONTAINER"], "psql",
        "-XAtq", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "aion",
    ], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as blocker:
        try:
            blocker.stdin.write("DO $$ BEGIN PERFORM pg_advisory_lock(49001); END $$;\n\\echo ready\n")
            blocker.stdin.flush()
            assert blocker.stdout.readline().strip() == "ready"
            yield
        finally:
            blocker.communicate("\\q\n", timeout=5)


def exercise(folder):
    archive = folder / "resume.json"
    archive.write_text(json.dumps([fixture("resume-first"), {}, fixture("resume-second")]))
    sql("""
        CREATE SEQUENCE ingestion.retry_once;
        CREATE SEQUENCE ingestion.retry_exhausted;
        GRANT USAGE ON SEQUENCE ingestion.retry_once,ingestion.retry_exhausted TO aion_ingestion;
        CREATE FUNCTION ingestion.synthetic_import_interrupt() RETURNS trigger LANGUAGE plpgsql AS $$
        BEGIN
            IF NEW.external_id='resume-second' THEN
                PERFORM pg_advisory_xact_lock(49001);
            ELSIF NEW.external_id='retry-once' AND nextval('ingestion.retry_once')=1 THEN
                RAISE EXCEPTION 'synthetic transient failure';
            ELSIF NEW.external_id='retry-exhausted' THEN
                PERFORM nextval('ingestion.retry_exhausted');
                RAISE EXCEPTION 'synthetic persistent failure';
            END IF;
            RETURN NEW;
        END $$;
        CREATE TRIGGER synthetic_interrupt BEFORE INSERT ON ingestion.conversations
        FOR EACH ROW EXECUTE FUNCTION ingestion.synthetic_import_interrupt();
    """)
    filler = folder / "filler.json"
    filler.write_text(json.dumps([fixture("filler")]))
    zipped = folder / "filler.zip"
    with zipfile.ZipFile(zipped, "w", zipfile.ZIP_DEFLATED) as package:
        package.write(filler, "conversations.json")
    rabbit("stop_app")
    with hold_resume_lock(), running() as process:
        job = cli("import", "resumable", archive, "--background")
        job_id = job["id"]
        assert job["state"] == "queued" and cli("report", job_id) == job
        assert sql(f"SELECT published_at IS NULL FROM ingestion.import_tasks WHERE job='{job_id}'") == "t"
        api("accounts/resumable", 409)
        assert cli("import", "resumable", archive, success=False)["error"] == "import_in_progress"
        fillers = [cli("import", f"filler-{i}", upload, "--background")["id"]
                   for i, upload in enumerate((zipped, filler, filler))]
        # A previously confirmed command can be lost with the broker volume.
        sql(f"UPDATE ingestion.import_tasks SET published_at=now()-interval '11 minutes' WHERE job='{fillers[0]}'")
        assert cli("import", "full", filler, "--background", success=False)["error"] == "queue_full"
        rabbit("start_app")
        partial = wait_for(job_id, lambda j: j["report"]["rejected"] == 1)
        assert partial["state"] == "running" and partial["report"]["accepted"] == 1
        first_write = sql("SELECT xmin::text FROM ingestion.conversations WHERE external_id='resume-first'")
        assert first_write
        process.kill()
        process.wait(timeout=5)
    with running():
        result = wait_for(job_id, lambda j: j["state"] == "completed")
        assert result["report"] == dict(accepted=2, rejected=1, invalid_records=[2])
        assert sql("SELECT xmin::text FROM ingestion.conversations WHERE external_id='resume-first'") == first_write
        assert sql(f"SELECT count(*) FROM ingestion.import_tasks WHERE job='{job_id}'") == "0"
        for extra in fillers:
            wait_for(extra, lambda j: j["state"] == "completed")

        for case, state in [("retry-once", "completed"), ("retry-exhausted", "failed"), ("invalid", "failed")]:
            archive.write_text("invalid json" if case == "invalid" else json.dumps([fixture(case)]))
            submitted = cli("import", case, archive, "--background")
            wait_for(submitted["id"], lambda j: j["state"] in ("completed", "failed"))
            assert cli("report", submitted["id"])["state"] == state
        assert sql("SELECT last_value FROM ingestion.retry_once") == "2"
        assert sql("SELECT last_value FROM ingestion.retry_exhausted") == "3"
        assert sql("SELECT count(*) FROM ingestion.import_tasks") == "0"
        queue = "aion.import.v1." + os.environ["WORKSPACE"] + ".dead"
        deadline = time.monotonic() + 10
        while True:
            queues = json.loads(rabbit("list_queues", "name", "messages_ready", "--formatter", "json"))
            if next(row for row in queues if row["name"] == queue)["messages_ready"] == 2:
                break
            assert time.monotonic() < deadline, queues
        erase = cli("forget", "resumable")
        assert cli("forget", "resumable", "--confirm", erase["revision"]) == {"deleted": True}
        api("imports/" + job_id, 404)
        foreign_job = fillers[0]
    os.environ["WORKSPACE"] = str(uuid.uuid4())
    with running():
        api("imports/" + foreign_job, 404)


with tempfile.TemporaryDirectory() as temp:
    os.environ["WORKSPACE"] = str(uuid.uuid4())
    exercise(Path(temp))
print("RabbitMQ background import drill passed")
