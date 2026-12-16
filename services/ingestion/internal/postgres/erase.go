package postgres

import (
	"context"
	"database/sql"
	"errors"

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
	var result string
	if err := s.DB.QueryRowContext(ctx, `SELECT ingestion.erase_account($1,$2,$3)`, s.Workspace, alias, revision).Scan(&result); err != nil {
		return err
	}
	switch result {
	case "deleted":
		return nil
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
