package service

import (
	"maps"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

type rateCache struct {
	mu        sync.RWMutex
	rates     map[string]decimal.Decimal
	fetchedAt time.Time
	ttl       time.Duration
	now       func() time.Time
}

func newRateCache(ttl time.Duration) *rateCache {
	return &rateCache{ttl: ttl, now: time.Now}
}

func (c *rateCache) get() (map[string]decimal.Decimal, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.rates == nil || c.now().Sub(c.fetchedAt) > c.ttl {
		return nil, false
	}
	return maps.Clone(c.rates), true
}

func (c *rateCache) set(rates map[string]decimal.Decimal) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.rates = maps.Clone(rates)
	c.fetchedAt = c.now()
}
