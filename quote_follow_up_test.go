package traefik_quote_follow_up

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func build(t *testing.T, cfg *Config) http.Handler {
	t.Helper()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) { rw.WriteHeader(http.StatusOK) })
	h, err := New(context.Background(), next, cfg, "test")
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHeadersCrossYear(t *testing.T) {
	h := build(t, &Config{QuoteDate: "2026-12-30", ClientName: "Alex"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Header().Get("X-Follow-Up-Day-2") != "2027-01-01" ||
		rec.Header().Get("X-Follow-Up-Day-5") != "2027-01-04" ||
		rec.Header().Get("X-Follow-Up-Day-9") != "2027-01-08" {
		t.Fatalf("unexpected headers: %v", rec.Header())
	}
}

func TestPathReturnsMessages(t *testing.T) {
	h := build(t, &Config{QuoteDate: "2028-02-28", ClientName: "Alex"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/quote-follow-up", nil))
	body := rec.Body.String()
	for _, want := range []string{"2028-03-01", "2028-03-04", "2028-03-08", "Hi Alex"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q: %s", want, body)
		}
	}
}

func TestInvalidDatePassesThrough(t *testing.T) {
	h := build(t, &Config{QuoteDate: "not-a-date"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Follow-Up-Day-2") != "" {
		t.Fatalf("expected clean pass-through, got %d %v", rec.Code, rec.Header())
	}
}
