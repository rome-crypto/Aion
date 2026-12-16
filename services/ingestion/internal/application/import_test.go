package application

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

type interrupted struct {
	cancel   context.CancelFunc
	finished Job
}

func (i *interrupted) Start(context.Context, string, string) (string, error) { return "one", nil }

func (i *interrupted) Save(context.Context, string, domain.Conversation) error {
	i.cancel()
	return nil
}

func (i *interrupted) Finish(ctx context.Context, j Job) error { i.finished = j; return ctx.Err() }

func TestInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	store := &interrupted{cancel: cancel}
	imp := Importer{store, func(_ io.Reader, _ bool, send func(*domain.Conversation) error) error {
		if err := send(&domain.Conversation{}); err != nil {
			return err
		}
		return send(&domain.Conversation{})
	}}
	_, err := imp.Run(ctx, "a", "b", nil, false)
	if !errors.Is(err, context.Canceled) || store.finished.Report.Accepted != 1 || store.finished.State != "failed" {
		t.Fatal("lost partial report")
	}
}
