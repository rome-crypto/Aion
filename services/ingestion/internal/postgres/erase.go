package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
)

func (s Store) Preview(ctx context.Context, alias string) (a.Preview, error) {
	var p a.Preview
	var busy bool
	err := s.DB.QueryRowContext(ctx, `WITH target AS (
 SELECT id,revision FROM ingestion.accounts WHERE workspace_id=$1 AND source='chatgpt' AND alias=$2
 ), chats AS (SELECT id FROM ingestion.conversations WHERE account=(SELECT id FROM target)),
 nodes AS (SELECT id FROM ingestion.messages WHERE conversation IN (SELECT id FROM chats)),
 jobs AS (SELECT state FROM ingestion.jobs WHERE account=(SELECT id FROM target))
 SELECT revision, (SELECT count(*) FROM chats), (SELECT count(*) FROM nodes),
 (SELECT count(*) FROM ingestion.versions WHERE message IN (SELECT id FROM nodes)),
 (SELECT count(*) FROM jobs), EXISTS(SELECT FROM jobs WHERE state='running') FROM target`, s.Workspace, alias).Scan(&p.Revision, &p.Conversations, &p.Nodes, &p.Versions, &p.Jobs, &busy)
	if errors.Is(err, sql.ErrNoRows) {
		return a.Preview{}, a.ErrMissing
	}
	if busy {
		return a.Preview{}, a.ErrBusy
	}
	return p, err
}

func (s Store) Erase(ctx context.Context, alias, revision string) error {
	lock, err := lockLedger(s.LedgerDir)
	if err != nil {
		return err
	}
	defer lock.Close()
	raw, err := os.ReadFile(filepath.Join(s.LedgerDir, "state.json"))
	if err != nil {
		return err
	}
	var external checkpoint
	if err = json.Unmarshal(raw, &external); err != nil || external.Pending {
		return errLedger
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// A repair must wait for this transaction even if the service dies.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(19003)`); err != nil {
		return err
	}
	before, err := readCheckpoint(ctx, tx)
	if err != nil || !before.covers(external) || !external.covers(before) {
		return errLedger
	}
	var result string
	if err = tx.QueryRowContext(ctx, `SELECT ingestion.erase_guarded_account($1,$2,$3)`, s.Workspace, alias, revision).Scan(&result); err != nil {
		return err
	}
	if result == "deleted" {
		after, err := readCheckpoint(ctx, tx)
		if err != nil || !after.covers(before) || len(after.Deletions) != len(before.Deletions)+1 {
			return errLedger
		}
		before.Pending = true
		if err = writeCheckpoint(s.LedgerDir, before); err != nil {
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
		return writeCheckpoint(s.LedgerDir, after)
	}
	switch result {
	case "busy":
		return a.ErrBusy
	case "stale":
		return a.ErrStale
	case "missing":
		return a.ErrMissing
	default:
		return errors.New("unexpected erasure outcome")
	}
}
