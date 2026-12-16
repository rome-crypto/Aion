package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

type tombstone struct {
	Workspace string `json:"workspace_id"`
	DeletedAt string `json:"deleted_at"`
}

type checkpoint struct {
	Lineage   string               `json:"lineage"`
	Deletions map[string]tombstone `json:"deletions"`
	Pending   bool                 `json:"pending"`
}

var errLedger = errors.New("independent deletion ledger unavailable or out of sync")

func lockLedger(dir string) (*os.File, error) {
	info, err := os.Stat(dir)
	if !filepath.IsAbs(dir) || err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errLedger
	}
	lock, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, err
	}
	return lock, nil
}

func readCheckpoint(ctx context.Context, tx *sql.Tx) (checkpoint, error) {
	var state checkpoint
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT state FROM ingestion.backup_checkpoint`).Scan(&raw)
	if err == nil {
		err = json.Unmarshal(raw, &state)
	}
	return state, err
}

func (c checkpoint) covers(previous checkpoint) bool {
	if c.Lineage == "" || c.Lineage != previous.Lineage || c.Deletions == nil || previous.Deletions == nil {
		return false
	}
	for account, deletion := range previous.Deletions {
		if got, ok := c.Deletions[account]; !ok || got != deletion {
			return false
		}
	}
	return true
}

// Persist the replacement and directory entry before allowing PostgreSQL to commit.
func writeCheckpoint(dir string, state checkpoint) error {
	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()
	file, err := os.CreateTemp(dir, ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(state)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	if err = os.Rename(file.Name(), filepath.Join(dir, "state.json")); err != nil {
		return err
	}
	return directory.Sync()
}
