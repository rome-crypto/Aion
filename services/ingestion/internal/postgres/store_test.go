package postgres

import (
	"database/sql"
	"errors"
	"os"
	"syscall"
	"testing"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
	"github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

func testStore(t *testing.T) Store {
	t.Helper()
	if os.Getenv("AION_TEST_DB") != "yes" {
		t.Skip("requires make integration")
	}
	db, err := sql.Open("postgres", "host=127.0.0.1 port="+os.Getenv("AION_DB_PORT")+" user=aion_ingestion dbname=aion sslmode=disable password="+os.Getenv("ARCHIVE_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	var workspace string
	if err = db.QueryRow("SELECT gen_random_uuid()").Scan(&workspace); err != nil {
		t.Fatal(err)
	}
	return Store{DB: db, Workspace: workspace, LedgerDir: os.Getenv("AION_LEDGER_DIR")}
}

func TestRollback(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	job, err := s.Start(ctx, "rollback", s.Workspace)
	if err != nil {
		t.Fatal(err)
	}
	missing := "absent"
	c := domain.Conversation{ID: "id", Raw: []byte("{}"), Nodes: []domain.Message{{Node: "node", Parent: &missing, Raw: []byte("null")}}}
	if s.Save(ctx, job, c) == nil {
		t.Fatal("broken FK committed")
	}
	b, err := s.Read(ctx, "list", "", 0)
	if err != nil || string(b) != "[]" {
		t.Fatal("partial conversation")
	}
	c.Nodes[0].Parent = nil
	if err = s.Save(ctx, job, c); err != nil {
		t.Fatal(err)
	}
	if err = s.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	var state string
	var accepted int
	if err = s.DB.QueryRow("SELECT state, (report->>'accepted')::int FROM ingestion.jobs WHERE id=$1", job).Scan(&state, &accepted); err != nil || state != "failed" || accepted != 1 {
		t.Fatal("restart lost checkpoint", err)
	}
}

func TestEraseExcludesRunningJobAndCompetingDelete(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	job, err := s.Start(ctx, "one", s.Workspace)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Preview(ctx, "one"); !errors.Is(err, a.ErrBusy) {
		t.Fatal("preview during import", err)
	}
	if err = s.Erase(ctx, "one", s.Workspace); !errors.Is(err, a.ErrBusy) {
		t.Fatal("erase during import", err)
	}
	if err = s.Finish(ctx, a.Job{ID: job, State: "completed"}); err != nil {
		t.Fatal(err)
	}
	p, err := s.Preview(ctx, "one")
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- s.Erase(ctx, "one", p.Revision) }()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || (!errors.Is(second, a.ErrMissing) && !errors.Is(second, syscall.EWOULDBLOCK)) {
		t.Fatalf("expected one commit and one rejected erasure, got %v, %v", first, second)
	}
	if err = s.Erase(ctx, "one", p.Revision); !errors.Is(err, a.ErrMissing) {
		t.Fatalf("expected the retry to find no account, got %v", err)
	}
}
