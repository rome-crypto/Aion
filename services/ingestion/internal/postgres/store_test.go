package postgres

import (
	"database/sql"
	"os"
	"testing"

	"github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

func TestRollback(t *testing.T) {
	if os.Getenv("AION_TEST_DB") != "yes" {
		t.Skip("requires make integration")
	}
	db, err := sql.Open("postgres", "host=127.0.0.1 port=55432 user=aion_ingestion dbname=aion sslmode=disable password="+os.Getenv("ARCHIVE_PASSWORD"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var workspace string
	if err = db.QueryRow("SELECT gen_random_uuid()").Scan(&workspace); err != nil {
		t.Fatal(err)
	}
	s := Store{db, workspace}
	ctx := t.Context()
	job, err := s.Start(ctx, "rollback", workspace)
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
	if err = db.QueryRow("SELECT state, (report->>'accepted')::int FROM ingestion.jobs WHERE id=$1", job).Scan(&state, &accepted); err != nil || state != "failed" || accepted != 1 {
		t.Fatal("restart lost checkpoint", err)
	}
}
