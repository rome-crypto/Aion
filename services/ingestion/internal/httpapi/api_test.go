package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rome-crypto/Aion/services/ingestion/internal/application"
)

func TestUploadBoundary(t *testing.T) {
	token := strings.Repeat("a", 64)
	h := Handler(token, "", application.Importer{}, nil, nil)
	for _, tc := range []struct {
		auth   string
		status int
	}{{"", 401}, {token, 413}} {
		r := httptest.NewRequest("POST", "/api/v1/imports?account=demo", nil)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+tc.auth)
		r.ContentLength = application.MaxUpload + 1
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || !UUID.MatchString(w.Header().Get("X-Correlation-ID")) {
			t.Fatal(w.Code)
		}
	}
}

func TestEraseFailsClosed(t *testing.T) {
	token, erase := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, tc := range []struct {
		configured, credential, match string
		status                        int
	}{
		{"", token, "", 401}, {token, token, "", 401}, {erase, token, "", 401}, {erase, erase, "", 428}, {erase, erase, "*", 400}, {erase, erase, `W/"old"`, 400},
	} {
		h := Handler(token, tc.configured, application.Importer{}, nil, nil)
		r := httptest.NewRequest("DELETE", "/api/v1/accounts/test", nil)
		r.Header.Set("Authorization", "Bearer "+tc.credential)
		if tc.match != "" {
			r.Header.Set("If-Match", tc.match)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("want %d got %d", tc.status, w.Code)
		}
	}
}
