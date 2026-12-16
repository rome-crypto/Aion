package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
	d "github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

type Store struct {
	DB        *sql.DB
	Workspace string
	LedgerDir string
}

// Recover is called only after acquiring the exclusive local listener.
func (s Store) Recover(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE ingestion.jobs j SET state='failed',finished=now()
 FROM ingestion.accounts a WHERE a.id=j.account AND a.workspace_id=$1 AND j.state='running' AND NOT j.background`, s.Workspace)
	return err
}

func (s Store) Start(ctx context.Context, alias, corr string) (string, error) {
	return s.start(ctx, s.DB, alias, corr, false)
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (s Store) start(ctx context.Context, db rowQuerier, alias, corr string, background bool) (string, error) {
	var id string
	err := db.QueryRowContext(ctx, `WITH a AS (
 INSERT INTO ingestion.accounts(workspace_id,source,alias) VALUES($1,'chatgpt',$2)
 ON CONFLICT(workspace_id,source,alias) DO UPDATE SET revision=gen_random_uuid() RETURNING id)
 INSERT INTO ingestion.jobs(account,correlation,state,background) SELECT id,$3,'running',$4 FROM a RETURNING id`,
		s.Workspace, alias, corr, background).Scan(&id)
	return id, importConflict(err)
}

func (s Store) Finish(ctx context.Context, j a.Job) error {
	b, err := json.Marshal(j.Report)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `UPDATE ingestion.jobs j SET state=$1,report=$2,finished=now() FROM ingestion.accounts a WHERE j.id=$3 AND j.account=a.id AND a.workspace_id=$4`, j.State, string(b), j.ID, s.Workspace)
	return err
}

func (s Store) Save(ctx context.Context, job string, c d.Conversation) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = s.saveConversation(ctx, tx, job, c); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE ingestion.jobs SET report=jsonb_build_object('accepted',coalesce((report->>'accepted')::int,0)+1) WHERE id=$1`, job)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s Store) saveConversation(ctx context.Context, tx *sql.Tx, job string, c d.Conversation) error {
	var id string
	err := tx.QueryRowContext(ctx, `INSERT INTO ingestion.conversations(account,external_id,title,raw)
 SELECT a.id,$1,$2,$3 FROM ingestion.accounts a JOIN ingestion.jobs j ON j.account=a.id WHERE j.id=$4 AND a.workspace_id=$5 AND j.state='running'
 ON CONFLICT(account,external_id) DO UPDATE SET title=excluded.title,raw=excluded.raw RETURNING id`, c.ID, c.Title, c.Raw, job, s.Workspace).Scan(&id)
	if err != nil {
		return err
	}
	nodes, err := json.Marshal(c.Nodes)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `WITH batch AS (
 SELECT *,decode(raw,'base64') AS original FROM jsonb_to_recordset($1::jsonb)
 AS n(node text,parent text,external_id text,role text,body text,created float8,raw text)), changed AS (
 INSERT INTO ingestion.messages AS m(conversation,node,parent,external_id,role,body,created,digest)
 SELECT $2,node,parent,external_id,role,body,created,sha256(original) FROM batch
 ON CONFLICT(conversation,node) DO UPDATE SET parent=excluded.parent,external_id=excluded.external_id,role=excluded.role,body=excluded.body,created=excluded.created,digest=excluded.digest
 WHERE (m.digest,m.parent) IS DISTINCT FROM (excluded.digest,excluded.parent) RETURNING id,node,digest)
 INSERT INTO ingestion.versions(message,digest,raw) SELECT id,digest,original FROM changed JOIN batch USING(node) ON CONFLICT DO NOTHING`, string(nodes), id)
	return err
}

func (s Store) Read(ctx context.Context, kind, arg string, offset int) ([]byte, error) {
	const scope = ` FROM ingestion.conversations c JOIN ingestion.accounts a ON a.id=c.account `
	const messages = `SELECT m.id,m.conversation,m.node,m.parent,m.role,m.body,m.external_id,m.created ` + scope + ` JOIN ingestion.messages m ON m.conversation=c.id WHERE a.workspace_id=$1 AND m.role<>'' `
	var query string
	args := []any{s.Workspace, arg, offset}
	switch kind {
	case "ready":
		query = `SELECT json_build_object('ready',true) WHERE has_table_privilege('ingestion.jobs','SELECT') AND has_function_privilege('ingestion.erase_guarded_account(uuid,text,uuid)','EXECUTE') AND has_table_privilege('ingestion.backup_checkpoint','SELECT') AND has_table_privilege('ingestion.import_tasks','SELECT')`
		args = nil
	case "job":
		query = `SELECT json_build_object('id',j.id,'state',CASE WHEN NOT t.started AND j.state='running' THEN 'queued' ELSE j.state END,
 'report',CASE WHEN j.background THEN coalesce(j.report,'{"accepted":0,"rejected":0}'::jsonb) ELSE j.report END)
 FROM ingestion.jobs j JOIN ingestion.accounts a ON j.account=a.id LEFT JOIN ingestion.import_tasks t ON t.job=j.id
 WHERE a.workspace_id=$1 AND j.id=$2`
		args = args[:2]
	case "raw":
		query = `SELECT c.raw` + scope + `WHERE a.workspace_id=$1 AND c.id=$2`
		args = args[:2]
	default:
		switch kind {
		case "list":
			query = `SELECT c.id,c.title,c.external_id,a.alias AS account` + scope + `WHERE a.workspace_id=$1 ORDER BY c.id LIMIT 50 OFFSET $2`
			args = []any{s.Workspace, offset}
		case "messages":
			query = messages + `AND c.id=$2 ORDER BY m.created,m.id LIMIT 50 OFFSET $3`
		case "search":
			query = messages + `AND m.document @@ (plainto_tsquery('english',$2) || plainto_tsquery('russian',$2)) ORDER BY m.id LIMIT 50 OFFSET $3`
		default:
			return nil, d.Invalid
		}
		query = `SELECT coalesce(json_agg(t),'[]') FROM (` + query + `) t`
	}
	var b []byte
	err := s.DB.QueryRowContext(ctx, query, args...).Scan(&b)
	return b, err
}
