package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Polikarpov00/gw-analytics/internal/storages"
)

type fakeStats struct {
	got    storages.StatsQuery
	counts []storages.EventCount
	err    error
}

func (f *fakeStats) EventCounts(_ context.Context, q storages.StatsQuery) ([]storages.EventCount, error) {
	f.got = q
	return f.counts, f.err
}

func (f *fakeStats) Latency(_ context.Context, q storages.StatsQuery) ([]storages.LatencyStats, error) {
	f.got = q
	return nil, f.err
}

func (f *fakeStats) Errors(_ context.Context, q storages.StatsQuery) ([]storages.ErrorStats, error) {
	f.got = q
	return nil, f.err
}

var fixedNow = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func newTestHandler(f *fakeStats) http.Handler {
	h := New(f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.now = func() time.Time { return fixedNow }
	return h.Routes()
}

func do(t *testing.T, routes http.Handler, url string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestStats_Defaults(t *testing.T) {
	f := &fakeStats{}
	rec := do(t, newTestHandler(f), "/api/v1/stats/latency")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if f.got.Period != storages.PeriodMinute {
		t.Errorf("period = %q, want 1m", f.got.Period)
	}
	if !f.got.To.Equal(fixedNow) || !f.got.From.Equal(fixedNow.Add(-60*time.Minute)) {
		t.Errorf("range = [%v, %v), want last 60 minutes", f.got.From, f.got.To)
	}

	var body struct {
		Items json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if string(body.Items) != "[]" {
		t.Errorf("items = %s, want []", body.Items)
	}
}

func TestStats_ExplicitRange(t *testing.T) {
	f := &fakeStats{counts: []storages.EventCount{
		{Bucket: fixedNow, Type: "deposit", Status: "success", Count: 3},
	}}
	rec := do(t, newTestHandler(f),
		"/api/v1/stats/events?period=1h&from=2026-12-20T00:00:00Z&to=2026-12-21T00:00:00Z")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if f.got.Period != storages.PeriodHour {
		t.Errorf("period = %q, want 1h", f.got.Period)
	}
	if f.got.From != time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC) {
		t.Errorf("from = %v", f.got.From)
	}

	var body statsResponse[storages.EventCount]
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 || body.Items[0].Count != 3 || body.Items[0].Type != "deposit" {
		t.Errorf("items = %+v", body.Items)
	}
}

func TestStats_BadRequest(t *testing.T) {
	cases := map[string]string{
		"unknown period":   "/api/v1/stats/errors?period=2m",
		"bad from":         "/api/v1/stats/errors?from=yesterday",
		"bad to":           "/api/v1/stats/errors?to=2026-12-21",
		"from after to":    "/api/v1/stats/errors?from=2026-12-21T00:00:00Z&to=2026-12-20T00:00:00Z",
		"from equals to":   "/api/v1/stats/errors?from=2026-12-21T00:00:00Z&to=2026-12-21T00:00:00Z",
		"too many buckets": "/api/v1/stats/errors?period=1m&from=2026-01-01T00:00:00Z&to=2026-12-21T00:00:00Z",
	}
	for name, url := range cases {
		t.Run(name, func(t *testing.T) {
			f := &fakeStats{}
			rec := do(t, newTestHandler(f), url)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body = %s", rec.Code, rec.Body)
			}
			if f.got.Period != "" {
				t.Error("storage must not be called on bad request")
			}
		})
	}
}

func TestStats_StorageError(t *testing.T) {
	f := &fakeStats{err: errors.New("clickhouse is down")}
	rec := do(t, newTestHandler(f), "/api/v1/stats/events")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if want := `{"error":"internal error"}` + "\n"; rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body.String(), want)
	}
}

func TestStats_MethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler(&fakeStats{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/stats/events", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
