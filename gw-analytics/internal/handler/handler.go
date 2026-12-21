package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Polikarpov00/gw-analytics/internal/storages"
)

const (
	defaultBuckets = 60
	maxBuckets     = 1000
)

type StatsReader interface {
	EventCounts(ctx context.Context, q storages.StatsQuery) ([]storages.EventCount, error)
	Latency(ctx context.Context, q storages.StatsQuery) ([]storages.LatencyStats, error)
	Errors(ctx context.Context, q storages.StatsQuery) ([]storages.ErrorStats, error)
}

type Handler struct {
	stats StatsReader
	log   *slog.Logger
	now   func() time.Time
}

func New(stats StatsReader, log *slog.Logger) *Handler {
	return &Handler{stats: stats, log: log, now: time.Now}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/stats/events", serveStats(h, h.stats.EventCounts))
	mux.HandleFunc("GET /api/v1/stats/latency", serveStats(h, h.stats.Latency))
	mux.HandleFunc("GET /api/v1/stats/errors", serveStats(h, h.stats.Errors))
	return mux
}

type statsResponse[T any] struct {
	Period storages.Period `json:"period"`
	From   time.Time       `json:"from"`
	To     time.Time       `json:"to"`
	Items  []T             `json:"items"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func serveStats[T any](h *Handler, fetch func(context.Context, storages.StatsQuery) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q, err := h.parseQuery(r)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		items, err := fetch(r.Context(), q)
		if err != nil {
			h.log.Error("stats query failed",
				slog.String("path", r.URL.Path),
				slog.String("period", string(q.Period)),
				slog.Any("error", err))
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		if items == nil {
			items = []T{}
		}
		writeJSON(w, http.StatusOK, statsResponse[T]{Period: q.Period, From: q.From, To: q.To, Items: items})
	}
}

func (h *Handler) parseQuery(r *http.Request) (storages.StatsQuery, error) {
	v := r.URL.Query()

	period := storages.Period(v.Get("period"))
	if period == "" {
		period = storages.PeriodMinute
	}
	step, ok := period.Step()
	if !ok {
		return storages.StatsQuery{}, errors.New("period must be one of: 1m, 5m, 1h, 1d, 1w")
	}

	to := h.now().UTC()
	if s := v.Get("to"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return storages.StatsQuery{}, fmt.Errorf("to: expected RFC3339 time, got %q", s)
		}
		to = t.UTC()
	}

	from := to.Add(-defaultBuckets * step)
	if s := v.Get("from"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return storages.StatsQuery{}, fmt.Errorf("from: expected RFC3339 time, got %q", s)
		}
		from = t.UTC()
	}

	if !from.Before(to) {
		return storages.StatsQuery{}, errors.New("from must be before to")
	}
	if to.Sub(from) > maxBuckets*step {
		return storages.StatsQuery{}, fmt.Errorf("range too large: at most %d buckets of %s", maxBuckets, period)
	}
	return storages.StatsQuery{Period: period, From: from, To: to}, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
