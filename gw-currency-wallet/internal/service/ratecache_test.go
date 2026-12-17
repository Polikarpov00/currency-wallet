package service

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// newTestCache — кэш с «ручными часами»: время двигаем сами, без time.Sleep.
func newTestCache(ttl time.Duration) (*rateCache, *time.Time) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	c := newRateCache(ttl)
	c.now = func() time.Time { return now }
	return c, &now
}

func TestRateCache_EmptyIsMiss(t *testing.T) {
	c, _ := newTestCache(time.Minute)

	_, ok := c.get()

	assert.False(t, ok)
}

func TestRateCache_TTL(t *testing.T) {
	c, now := newTestCache(30 * time.Second)
	c.set(testRates())

	*now = now.Add(30 * time.Second) // ровно на границе — ещё свежий
	got, ok := c.get()
	assert.True(t, ok)
	assert.Equal(t, testRates(), got)

	*now = now.Add(time.Nanosecond) // чуть позже — протух
	_, ok = c.get()
	assert.False(t, ok)
}

func TestRateCache_ReturnsCopy(t *testing.T) {
	c, _ := newTestCache(time.Minute)
	src := testRates()
	c.set(src)

	src["USD"] = dec("999") // портим исходную map после set
	got, _ := c.get()
	got["RUB"] = dec("999") // портим то, что отдал get

	again, _ := c.get()
	assert.Equal(t, testRates(), again, "cache must not share maps with callers")
}

// Запускать с -race: без мьютекса детектор гонок здесь упадёт.
func TestRateCache_Concurrent(t *testing.T) {
	c := newRateCache(time.Minute)
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(2)
		go func() { defer wg.Done(); c.set(testRates()) }()
		go func() { defer wg.Done(); c.get() }()
	}
	wg.Wait()
}
