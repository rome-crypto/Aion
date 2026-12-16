package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rome-crypto/Aion/services/ingestion/internal/application"
)

func TestUploadBoundary(t *testing.T) {
	token := strings.Repeat("a", 64)
	h := Handler(token, application.Importer{}, nil)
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
