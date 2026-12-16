package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

const (
	ConnectorVersion = 1
	MaxAttempts      = 3
)

var ErrQueueFull = errors.New("import capacity reached")

type Command struct {
	ID, Generation string
}

type Task struct {
	Report
	Input, Digest []byte
	Zipped        bool
	Version       int
}

func (t Task) Resume(ctx context.Context, decode Stream, checkpoint func(*domain.Conversation, Report) error) error {
	digest := sha256.Sum256(t.Input)
	if t.Version != ConnectorVersion || !bytes.Equal(digest[:], t.Digest) {
		return domain.Invalid
	}
	report := t.Report
	cursor := report.Accepted + report.Rejected
	ordinal := 0
	err := decode(bytes.NewReader(t.Input), t.Zipped, func(c *domain.Conversation) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		ordinal++
		if ordinal <= cursor {
			return nil
		}
		report.record(c)
		return checkpoint(c, report)
	})
	if err == nil && (ordinal < cursor || report.Accepted == 0) {
		return domain.Invalid
	}
	return err
}

func RetryDelay(attempt int) time.Duration {
	return time.Second << (attempt - 1)
}
