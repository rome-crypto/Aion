package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
	d "github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

type Archive interface {
	Accounts
	Read(context.Context, string, string, int) ([]byte, error)
}

type Enqueuer interface {
	Enqueue(context.Context, string, string, []byte, bool) (a.Job, error)
}

var UUID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
var alias = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func correlation() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func fail(w http.ResponseWriter, status int, code, id string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "id": id})
}

func Handler(token, eraseToken string, imp a.Importer, store Archive, queue Enqueuer) http.Handler {
	secret := sha256.Sum256([]byte("Bearer " + token))
	eraseSecret := sha256.Sum256([]byte("Bearer " + eraseToken))
	busy := make(chan struct{}, 1)
	routes := map[string]string{"GET /api/v1/health/ready": "ready",
		"GET /api/v1/imports/{id}":                "job",
		"GET /api/v1/imports/{id}/report":         "job",
		"GET /api/v1/conversations":               "list",
		"GET /api/v1/conversations/{id}":          "raw",
		"GET /api/v1/conversations/{id}/messages": "messages",
		"POST /api/v1/search":                     "search"}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/accounts/{alias}", accountHandler(store))
	mux.HandleFunc("DELETE /api/v1/accounts/{alias}", accountHandler(store))
	mux.HandleFunc("GET /api/v1/health/live", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, `{"live":true}`) })
	for pattern, kind := range routes {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			arg := r.PathValue("id")
			offset := 0
			var err error
			if q := r.URL.Query().Get("offset"); q != "" {
				offset, err = strconv.Atoi(q)
			}
			if err != nil || offset < 0 || offset > 1000000 || arg != "" && !UUID.MatchString(arg) {
				fail(w, 400, "invalid_parameter", "")
				return
			}
			if kind == "search" {
				b, e := io.ReadAll(io.LimitReader(r.Body, 513))
				arg = strings.TrimSpace(string(b))
				if e != nil || len(b) > 512 || arg == "" || !utf8.Valid(b) || strings.ContainsRune(arg, 0) {
					fail(w, 400, "invalid_query", "")
					return
				}
			}
			b, err := store.Read(r.Context(), kind, arg, offset)
			if errors.Is(err, sql.ErrNoRows) {
				fail(w, 404, "not_found", "")
				return
			}
			if err != nil {
				fail(w, 503, "unavailable", "")
				return
			}
			w.Write(b)
		})
	}
	mux.HandleFunc("POST /api/v1/imports", func(w http.ResponseWriter, r *http.Request) {
		account := r.URL.Query().Get("account")
		mime := r.Header.Get("Content-Type")
		mode := r.URL.Query().Get("mode")
		if !alias.MatchString(account) || mime != "application/json" && mime != "application/zip" || mode != "" && mode != "background" {
			fail(w, 400, "invalid_parameters", "")
			return
		}
		if mode == "background" && queue == nil {
			fail(w, 503, "background_disabled", "")
			return
		}
		if r.ContentLength > a.MaxUpload {
			fail(w, 413, "too_large", "")
			return
		}
		select {
		case busy <- struct{}{}:
			defer func() { <-busy }()
		default:
			fail(w, 429, "busy", "")
			return
		}
		body := http.MaxBytesReader(w, r.Body, a.MaxUpload)
		corr := w.Header().Get("X-Correlation-ID")
		zipped := mime == "application/zip"
		var job a.Job
		var err error
		status := http.StatusCreated
		if mode == "background" {
			var input []byte
			input, err = io.ReadAll(body)
			if err == nil {
				job, err = queue.Enqueue(r.Context(), account, corr, input, zipped)
			}
			status = http.StatusAccepted
		} else {
			job, err = imp.Run(r.Context(), account, corr, body, zipped)
		}
		if err != nil {
			var size *http.MaxBytesError
			switch {
			case errors.Is(err, a.ErrBusy):
				fail(w, 409, "import_in_progress", job.ID)
			case errors.Is(err, a.ErrQueueFull):
				fail(w, 429, "queue_full", job.ID)
			case errors.Is(err, d.Invalid):
				fail(w, 422, "invalid_archive", job.ID)
			case errors.Is(err, d.TooLarge) || errors.As(err, &size):
				fail(w, 413, "too_large", job.ID)
			default:
				fail(w, 503, "import_failed", job.ID)
			}
			return
		}
		if status == http.StatusAccepted {
			w.Header().Set("Location", "/api/v1/imports/"+job.ID)
		}
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(job)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Correlation-ID", correlation())
		w.Header().Set("X-Content-Type-Options", "nosniff")
		got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		authorized := len(token) >= 32 && subtle.ConstantTimeCompare(got[:], secret[:]) == 1
		if r.Method == http.MethodDelete {
			authorized = len(eraseToken) >= 32 && eraseToken != token && subtle.ConstantTimeCompare(got[:], eraseSecret[:]) == 1
		}
		if !authorized {
			fail(w, 401, "unauthorized", "")
			return
		}
		if _, pattern := mux.Handler(r); pattern == "" {
			fail(w, 404, "not_found", "")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
