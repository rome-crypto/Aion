"""Synthetic local CLI → HTTP → PostgreSQL acceptance checks."""
from contextlib import contextmanager
import json
import os
import subprocess as sp
import tempfile
import time
import urllib.error
import urllib.request
import zipfile
from pathlib import Path

base = 'http://127.0.0.1:18084/api/v1/'
token = os.environ['AION_TOKEN']


def cli(*args, success=True):
    p = sp.run(['bin/aion', *args], capture_output=True, text=True, timeout=10)
    assert (p.returncode == 0) == success, (args[0], p.stderr)
    return json.loads(p.stdout)


def api(path, status=200, auth=True, method='GET', revision=None, erase=False):
    credential = os.environ['AION_ERASE_TOKEN'] if erase else token
    headers = {'Authorization': 'Bearer ' + credential} if auth else {}
    if revision:
        headers['If-Match'] = '"' + revision + '"'
    try:
        response = urllib.request.urlopen(urllib.request.Request(base + path, headers=headers, method=method), timeout=3)
    except urllib.error.HTTPError as error:
        response = error
    assert response.status == status and response.headers['X-Correlation-ID']
    return json.load(response)


def sql(statement):
    return sp.check_output(['docker','exec','-i',os.environ['AION_TEST_CONTAINER'],'psql','-XAt','-v','ON_ERROR_STOP=1','-U','postgres','aion'],
        input=statement, text=True).strip()


def node(parent, text):
    return dict(parent=parent, message=dict(author=dict(role='assistant'),content=dict(parts=[text])))


def exercise(folder):
    assert cli('version')['version']
    assert cli('doctor')['ready']
    assert api('conversations',401,False)['error']=='unauthorized'
    api('conversations?offset=-1',400)
    tree = dict(root=dict(message=None), a=node('root','проверка архивов'),
                b=node('a','running canarySynthetic'), c=node('a','alternative'))
    conversation = dict(id='same',title='test',mapping=tree,current_node='b')
    path = folder / 'input.json'
    path.write_text(json.dumps([conversation, {'mapping':{}}]))
    job = cli('import','one',path)
    assert job['report']==dict(accepted=1,rejected=1,invalid_records=[2]), job
    assert cli('report',job['id'])==api('imports/'+job['id'])==job
    archive = folder / 'input.zip'
    with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED) as z:
        z.write(path,'conversations.json')
    cli('import','one',archive)
    cli('import','two',archive)
    rows=cli('conversations','list')
    assert len(rows)==2 and {r['account'] for r in rows}=={'one','two'}
    cid=next(r['id'] for r in rows if r['account']=='one')
    assert cli('conversations','show',cid)==conversation
    assert len(cli('search','run'))==len(cli('search','архив'))==2
    assert len(api('conversations/'+cid+'/messages'))==3
    assert not api('conversations?offset=2') and not cli('conversations','list','2')
    tree['b']=node('a','edited')
    path.write_text(json.dumps([conversation]))
    cli('import','one',path)
    assert len(cli('search','running'))==1
    assert sql(f"SELECT count(*) FROM ingestion.versions v JOIN ingestion.messages m ON v.message=m.id WHERE conversation='{cid}' AND node='b'")=='2'
    path.write_text('['+json.dumps(conversation)+',')
    failed=cli('import','one',path,success=False)
    assert cli('report',failed['id'])['state']=='failed'
    assert len(cli('conversations','list'))==2
    assert sql("SELECT has_schema_privilege('aion_ingestion','public','usage'),has_table_privilege('aion_ingestion','ingestion.migrations','update')")=='f|f'
    target = 'accounts/one'
    preview = cli('forget','one')
    assert preview == dict(revision=preview['revision'], conversations=1, nodes=4, versions=5, jobs=4)
    revision = preview['revision']
    api(target,401,method='DELETE',revision=revision)
    api(target,428,method='DELETE',erase=True)
    api(target,401,erase=True)
    cli('import','one',archive)
    api(target,412,method='DELETE',revision=revision,erase=True)
    revision = api(target)['revision']
    account = sql(f"SELECT account FROM ingestion.conversations WHERE id='{cid}'")
    # Force the ledger insert to fail on this disposable instance only.
    sql("REVOKE INSERT ON ingestion.account_deletions FROM aion_eraser")
    try:
        api(target,503,method='DELETE',revision=revision,erase=True)
        assert api(target)['revision']==revision
        assert api('conversations/'+cid)['id']=='same'
    finally:
        sql("GRANT INSERT ON ingestion.account_deletions TO aion_eraser")
    ledger = Path(os.environ["AION_LEDGER_DIR"]) / "state.json"
    saved_ledger = ledger.with_suffix(".saved")
    ledger.rename(saved_ledger)
    try:
        api(target,503,method='DELETE',revision=revision,erase=True)
        assert api('conversations/'+cid)['id']=='same'
    finally:
        saved_ledger.rename(ledger)
    drill = None
    if os.environ.get('AION_TEST_BACKUP') == 'yes':
        from backup import Drill
        drill = Drill(folder)
    assert cli('forget','one','--confirm',revision)=={'deleted':True}
    api(target,404,method='DELETE',revision=revision,erase=True)
    api('conversations/'+cid,404)
    api('imports/'+job['id'],404)
    assert len(cli('search','архив'))==1
    assert sql(f"SELECT count(*) FROM ingestion.account_deletions WHERE account_id='{account}'")=='1'
    assert sql(f"SELECT count(*) FROM ingestion.messages WHERE conversation='{cid}'")=='0'
    assert sql("SELECT count(*) FROM ingestion.versions v LEFT JOIN ingestion.messages m ON v.message=m.id WHERE m.id IS NULL")=='0'
    assert sql("SELECT has_table_privilege('aion_ingestion','ingestion.accounts','delete'),has_table_privilege('aion_ingestion','ingestion.account_deletions','update')")=='f|f'
    cli('import','one',archive)
    api(target,412,method='DELETE',revision=revision,erase=True)
    if drill:
        replacement = sql("SELECT id FROM ingestion.accounts WHERE alias='one'")
        drill.verify(account, cid, job['id'], replacement)
    return cli('conversations','list')[0]['id'],api(target)['revision']


@contextmanager
def running():
    p=sp.Popen(['bin/ingestion'],stdout=sp.PIPE,stderr=sp.STDOUT)
    try:
        for _ in range(60):
            if p.poll() is not None:
                raise RuntimeError('service startup failed')
            try:
                api('health/ready')
                break
            except urllib.error.URLError:
                time.sleep(.05)
        else:
            raise RuntimeError('service did not become ready')
        yield p
    finally:
        if p.poll() is None:
            p.terminate()
        logs=p.communicate(timeout=5)[0]
        assert b'canarySynthetic' not in logs and token.encode() not in logs
        assert os.environ['AION_ERASE_TOKEN'].encode() not in logs


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as tmp:
        with running():
            cid, revision = exercise(Path(tmp))
        os.environ['WORKSPACE']=Path('/proc/sys/kernel/random/uuid').read_text().strip()
        with running():
            assert not cli('conversations','list')
            api('conversations/'+cid,404)
            api('accounts/one',404,method='DELETE',revision=revision,erase=True)
    print('Archive E2E passed')
