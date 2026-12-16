"""Synthetic local CLI → HTTP → PostgreSQL acceptance checks."""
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


def api(path, status=200, auth=True):
    headers = {'Authorization': 'Bearer ' + token} if auth else {}
    try:
        response = urllib.request.urlopen(urllib.request.Request(base + path, headers=headers), timeout=3)
    except urllib.error.HTTPError as error:
        response = error
    assert response.status == status and response.headers['X-Correlation-ID']
    return json.load(response)


def sql(statement):
    return sp.check_output(['docker','compose','--env-file','.env.archive','-f','compose.archive.yaml',
        'exec','-T','db','psql','-XAt','-v','ON_ERROR_STOP=1','-U','postgres','aion'],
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
    return cid


def serve(folder, foreign=None):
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
        if foreign:
            assert not cli('conversations','list')
            api('conversations/'+foreign,404)
        else:
            return exercise(folder)
    finally:
        p.terminate()
        logs=p.communicate(timeout=5)[0]
        assert b'canarySynthetic' not in logs and token.encode() not in logs


with tempfile.TemporaryDirectory() as tmp:
    cid=serve(Path(tmp))
    os.environ['WORKSPACE']=Path('/proc/sys/kernel/random/uuid').read_text().strip()
    serve(Path(tmp),cid)
print('Archive E2E passed')
