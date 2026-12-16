package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
	d "github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

func importConflict(err error) error {
	var constraint *pq.Error
	if errors.As(err, &constraint) && constraint.Code == "23505" && constraint.Constraint == "one_active_import_per_account" {
		return a.ErrBusy
	}
	return err
}

func (s Store) Enqueue(ctx context.Context, alias, correlation string, input []byte, zipped bool) (a.Job, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return a.Job{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('aion-import-workspace:'||$1,0))`, s.Workspace); err != nil {
		return a.Job{}, err
	}
	var count int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM ingestion.import_tasks t
 JOIN ingestion.jobs j ON j.id=t.job JOIN ingestion.accounts a ON a.id=j.account WHERE a.workspace_id=$1`, s.Workspace).Scan(&count)
	if err != nil {
		return a.Job{}, err
	}
	if count >= 4 {
		return a.Job{}, a.ErrQueueFull
	}
	id, err := s.start(ctx, tx, alias, correlation, true)
	if err != nil {
		return a.Job{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO ingestion.import_tasks(job,input,zipped,connector_version) VALUES($1,$2,$3,$4)`,
		id, input, zipped, a.ConnectorVersion); err != nil {
		return a.Job{}, err
	}
	if err = tx.Commit(); err != nil {
		return a.Job{}, err
	}
	return a.Job{ID: id, State: "queued"}, nil
}

func (s Store) PendingTask(ctx context.Context) (a.Command, error) {
	var cmd a.Command
	err := s.DB.QueryRowContext(ctx, `SELECT t.job,t.generation FROM ingestion.import_tasks t
 JOIN ingestion.jobs j ON j.id=t.job JOIN ingestion.accounts a ON a.id=j.account
 WHERE a.workspace_id=$1 AND t.available_at<=now() AND j.state='running'
 AND (t.published_at IS NULL OR t.published_at<now()-interval '10 minutes')
 ORDER BY t.available_at,t.job LIMIT 1`, s.Workspace).Scan(&cmd.ID, &cmd.Generation)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return cmd, err
}

func (s Store) ConfirmTask(ctx context.Context, cmd a.Command) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE ingestion.import_tasks t SET published_at=now() FROM ingestion.jobs j,ingestion.accounts a
 WHERE t.job=j.id AND j.account=a.id AND a.workspace_id=$1 AND t.job=$2 AND t.generation=$3`, s.Workspace, cmd.ID, cmd.Generation)
	return err
}

// ProcessTask returns whether to reject the delivery to the dead-letter queue.
// Errors leave the command unacknowledged, so it remains eligible for redelivery.
func (s Store) ProcessTask(ctx context.Context, cmd a.Command, decode a.Stream) (bool, error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	defer func() {
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if _, err := conn.ExecContext(release, `SELECT pg_advisory_unlock(hashtextextended('aion-import-job:'||$1,0))`, cmd.ID); err != nil {
			conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	// RabbitMQ can redeliver after a connection loss while the old worker is
	// still alive. Use the same SQL session for the lock and every write.
	if _, err = conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended('aion-import-job:'||$1,0))`, cmd.ID); err != nil {
		return false, err
	}
	var task a.Task
	var report []byte
	var attempt int
	err = conn.QueryRowContext(ctx, `UPDATE ingestion.import_tasks t SET attempts=least(attempts+1,$4),started=true
 FROM ingestion.jobs j,ingestion.accounts a WHERE t.job=j.id AND j.account=a.id AND a.workspace_id=$1
 AND t.job=$2 AND t.generation=$3 AND j.state='running' AND t.available_at<=now()
 RETURNING t.input,t.digest,t.zipped,t.connector_version,t.attempts,j.report`,
		s.Workspace, cmd.ID, cmd.Generation, a.MaxAttempts+1).
		Scan(&task.Input, &task.Digest, &task.Zipped, &task.Version, &attempt, &report)
	if errors.Is(err, sql.ErrNoRows) {
		var failed bool
		err = conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM ingestion.jobs j JOIN ingestion.accounts a ON j.account=a.id
 WHERE a.workspace_id=$1 AND j.id=$2 AND j.background AND j.state='failed')`, s.Workspace, cmd.ID).Scan(&failed)
		return failed, err
	}
	if err != nil {
		return false, err
	}
	if len(report) != 0 {
		if err = json.Unmarshal(report, &task.Report); err != nil {
			return false, err
		}
	}
	if attempt > a.MaxAttempts {
		return true, finishTask(ctx, conn, cmd.ID, "failed")
	}
	work, cancel := context.WithTimeout(ctx, 5*time.Minute)
	err = task.Resume(work, decode, func(c *d.Conversation, report a.Report) error {
		return s.saveCheckpoint(work, conn, cmd.ID, c, report)
	})
	cancel()
	switch {
	case err == nil:
		return false, finishTask(ctx, conn, cmd.ID, "completed")
	case errors.Is(err, d.Invalid) || errors.Is(err, d.TooLarge) || attempt == a.MaxAttempts:
		return true, finishTask(ctx, conn, cmd.ID, "failed")
	default:
		_, err = conn.ExecContext(ctx, `UPDATE ingestion.import_tasks SET generation=gen_random_uuid(),
 published_at=NULL,started=false,available_at=now()+$2*interval '1 second' WHERE job=$1`, cmd.ID, int(a.RetryDelay(attempt)/time.Second))
		return false, err
	}
}

func (s Store) saveCheckpoint(ctx context.Context, conn *sql.Conn, id string, c *d.Conversation, report a.Report) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if c != nil {
		if err = s.saveConversation(ctx, tx, id, *c); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ingestion.jobs SET report=$2 WHERE id=$1`, id, string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}

func finishTask(ctx context.Context, conn *sql.Conn, id, state string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE ingestion.jobs SET state=$2,finished=now(),
 report=coalesce(report,'{"accepted":0,"rejected":0}'::jsonb) WHERE id=$1`, id, state); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM ingestion.import_tasks WHERE job=$1`, id); err != nil {
		return err
	}
	return tx.Commit()
}
