package storages

import "time"

type Period string

const (
	PeriodMinute      Period = "1m"
	PeriodFiveMinutes Period = "5m"
	PeriodHour        Period = "1h"
	PeriodDay         Period = "1d"
	PeriodWeek        Period = "1w"
)

var periodSteps = map[Period]time.Duration{
	PeriodMinute:      time.Minute,
	PeriodFiveMinutes: 5 * time.Minute,
	PeriodHour:        time.Hour,
	PeriodDay:         24 * time.Hour,
	PeriodWeek:        7 * 24 * time.Hour,
}

// Step возвращает длительность периода; ok=false — такого периода нет.
func (p Period) Step() (time.Duration, bool) {
	d, ok := periodSteps[p]
	return d, ok
}

// StatsQuery — что считать: шаг и интервал [From, To) по времени создания события.
type StatsQuery struct {
	Period Period
	From   time.Time
	To     time.Time
}

// EventCount — сколько событий данного типа/статуса создано в корзине.
type EventCount struct {
	Bucket time.Time `json:"bucket"`
	Type   string    `json:"type"`
	Status string    `json:"status"`
	Count  uint64    `json:"count"`
}

// LatencyStats — задержка «создано в wallet → впервые получено analytics», мс.
type LatencyStats struct {
	Bucket time.Time `json:"bucket"`
	Events uint64    `json:"events"`
	AvgMs  float64   `json:"avg_ms"`
	P50Ms  float64   `json:"p50_ms"`
	P95Ms  float64   `json:"p95_ms"`
	P99Ms  float64   `json:"p99_ms"`
	MaxMs  int64     `json:"max_ms"`
}

// ErrorStats — доля неуспешных операций и доля повторных доставок.
type ErrorStats struct {
	Bucket       time.Time `json:"bucket"`
	Events       uint64    `json:"events"`
	Failed       uint64    `json:"failed"`
	ErrorRate    float64   `json:"error_rate"`
	Deliveries   uint64    `json:"deliveries"`
	Redeliveries uint64    `json:"redeliveries"`
	RetryRate    float64   `json:"retry_rate"`
}
