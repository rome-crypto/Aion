package application

import (
	"context"
	"io"
	"time"

	"github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

const MaxUpload = 64 << 20

type Report struct {
	Accepted       int   `json:"accepted"`
	Rejected       int   `json:"rejected"`
	InvalidRecords []int `json:"invalid_records,omitempty"`
}
type Job struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Report Report `json:"report"`
}

func (r *Report) record(conversation *domain.Conversation) {
	if conversation != nil {
		r.Accepted++
		return
	}
	r.Rejected++
	if r.Rejected <= 50 {
		r.InvalidRecords = append(r.InvalidRecords, r.Accepted+r.Rejected)
	}
}

type Stream func(io.Reader, bool, func(*domain.Conversation) error) error
type Archive interface {
	Start(context.Context, string, string) (string, error)
	Save(context.Context, string, domain.Conversation) error
	Finish(context.Context, Job) error
}
type Importer struct {
	Store  Archive
	Decode Stream
}

func (i Importer) Run(ctx context.Context, account, correlation string, r io.Reader, zipped bool) (Job, error) {
	id, err := i.Store.Start(ctx, account, correlation)
	if err != nil {
		return Job{}, err
	}
	job := Job{ID: id, State: "failed"}
	report := &job.Report
	err = i.Decode(r, zipped, func(c *domain.Conversation) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if c != nil {
			if err := i.Store.Save(ctx, id, *c); err != nil {
				return err
			}
		}
		report.record(c)
		return nil
	})
	if err == nil && report.Accepted == 0 {
		err = domain.Invalid
	}
	if err == nil {
		job.State = "completed"
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if e := i.Store.Finish(finish, job); e != nil {
		return job, e
	}
	return job, err
}
