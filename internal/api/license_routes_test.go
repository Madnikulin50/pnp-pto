package api

// Тест permit-защиты маршрутов ПТО (specs/010 US3): 7 защищённых маршрутов
// под guard (включая GET ВОР), worker-results и status открыты, probe есть.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestPtoLicenseRoutesGuarded(t *testing.T) {
	t.Setenv("AGENT_LICENSE_REQUIRED", "true")
	t.Setenv("AGENT_SHARED_SECRET", "pto-test-secret")

	s := &Server{}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					w.WriteHeader(http.StatusTeapot)
				}
			}()
			next.ServeHTTP(w, req)
		})
	})
	s.Routes(r)

	protected := []struct{ method, path string }{
		{http.MethodPost, "/kits/k1/files"},
		{http.MethodGet, "/kits/k1/files/a.xlsx"},
		{http.MethodPost, "/kits/k1/processing"},
		{http.MethodPost, "/kits/k1/restart"},
		{http.MethodGet, "/kits/k1/vor.xlsx"},
		{http.MethodGet, "/kits/k1/vor.json"},
		{http.MethodGet, "/kits/k1/extraction"},
	}
	for _, tc := range protected {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("%s %s without permit: %d", tc.method, tc.path, rr.Code)
		}
	}

	open := []struct{ method, path string }{
		{http.MethodPost, "/kits/k1/worker-results"},
		{http.MethodGet, "/kits/k1/status"},
	}
	for _, tc := range open {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code == http.StatusForbidden {
			t.Fatalf("%s %s must be open", tc.method, tc.path)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/license-lease/verify", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("probe without permit: %d", rr.Code)
	}
}
