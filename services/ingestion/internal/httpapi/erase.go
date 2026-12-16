package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
)

type Accounts interface {
	Preview(context.Context, string) (a.Preview, error)
	Erase(context.Context, string, string) error
}

func accountHandler(store Accounts) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("alias")
		if !alias.MatchString(name) {
			fail(w, 400, "invalid_account", "")
			return
		}
		var err error
		if r.Method == http.MethodDelete {
			matches := r.Header.Values("If-Match")
			if len(matches) == 0 {
				fail(w, 428, "preview_required", "")
				return
			}
			if len(matches) != 1 || len(matches[0]) != 38 || matches[0][0] != '"' || matches[0][37] != '"' || !UUID.MatchString(matches[0][1:37]) {
				fail(w, 400, "invalid_revision", "")
				return
			}
			err = store.Erase(r.Context(), name, matches[0][1:37])
			if err == nil {
				json.NewEncoder(w).Encode(map[string]bool{"deleted": true})
				return
			}
		} else {
			var p a.Preview
			p, err = store.Preview(r.Context(), name)
			if err == nil {
				w.Header().Set("ETag", strconv.Quote(p.Revision))
				json.NewEncoder(w).Encode(p)
				return
			}
		}
		switch {
		case errors.Is(err, a.ErrMissing):
			fail(w, 404, "not_found", "")
		case errors.Is(err, a.ErrStale):
			fail(w, 412, "preview_stale", "")
		case errors.Is(err, a.ErrBusy):
			fail(w, 409, "import_in_progress", "")
		default:
			fail(w, 503, "unavailable", "")
		}
	}
}
