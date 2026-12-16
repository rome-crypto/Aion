package application

import "errors"

var (
	ErrBusy    = errors.New("import in progress")
	ErrStale   = errors.New("archive changed since preview")
	ErrMissing = errors.New("account not found")
)

type Preview struct {
	Revision      string `json:"revision"`
	Conversations int64  `json:"conversations"`
	Nodes         int64  `json:"nodes"`
	Versions      int64  `json:"versions"`
	Jobs          int64  `json:"jobs"`
}
