package inclasns

import (
	"context"
	"errors"
	"sync"
	"time"
)

// payload is a parsed response. Its value is shared and must not be modified.
type payload struct {
	value     any
	size      int // approximate bytes in memory
	fetchedAt time.Time
}

type cacheEntry struct {
	payload
	expiresAt time.Time
	lastUsed  time.Time
}

type inflightCall struct {
	done      chan struct{}
	payload   payload
	err       error
	abandoned bool
}

// responseCache is an in-memory read-through cache with singleflight coalescing. It never
// stores errors, and waiters retry when the request owner was canceled or had too little
// time left.
type responseCache struct {
	maxItems int
	maxBytes int
	now      func() time.Time

	mu         sync.Mutex
	totalBytes int
	entries    map[string]*cacheEntry
	inflight   map[string]*inflightCall
}

func newResponseCache(maxItems, maxBytes int, now func() time.Time) *responseCache {
	return &responseCache{
		maxItems: maxItems, maxBytes: maxBytes, now: now,
		entries:  make(map[string]*cacheEntry),
		inflight: make(map[string]*inflightCall),
	}
}

// get returns the cached payload for key or loads it once for all concurrent callers, and
// keeps it for ttl. load must validate the response: whatever it returns without an error
// is cached.
func (c *responseCache) get(ctx context.Context, key string, ttl time.Duration, load func(context.Context) (payload, error)) (p payload, cached bool, err error) {
	for {
		if err := ctx.Err(); err != nil {
			return payload{}, false, err
		}
		c.mu.Lock()
		if e, ok := c.entries[key]; ok {
			now := c.now()
			if now.Before(e.expiresAt) {
				e.lastUsed = now
				c.mu.Unlock()
				return e.payload, true, nil
			}
			c.removeLocked(key)
		}
		if call, busy := c.inflight[key]; busy {
			c.mu.Unlock()
			select {
			case <-call.done:
				if call.abandoned {
					continue
				}
				return call.payload, false, call.err
			case <-ctx.Done():
				return payload{}, false, ctx.Err()
			}
		}
		call := &inflightCall{done: make(chan struct{}), abandoned: true}
		c.inflight[key] = call
		c.mu.Unlock()
		return c.lead(ctx, key, ttl, call, load)
	}
}

// lead runs load as the owner. The deferred release also covers a panic in load, in
// which case the call stays abandoned and waiters load the response themselves.
func (c *responseCache) lead(ctx context.Context, key string, ttl time.Duration, call *inflightCall, load func(context.Context) (payload, error)) (payload, bool, error) {
	defer func() {
		c.mu.Lock()
		delete(c.inflight, key)
		if !call.abandoned && call.err == nil {
			c.putLocked(key, ttl, call.payload)
		}
		c.mu.Unlock()
		close(call.done)
	}()
	p, err := load(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return payload{}, false, ctxErr
	}
	var local *localDeadlineError
	if errors.As(err, &local) {
		return payload{}, false, err // the call stays abandoned
	}
	call.payload, call.err, call.abandoned = p, err, false
	return p, false, err
}

func (c *responseCache) removeLocked(key string) {
	if e, ok := c.entries[key]; ok {
		c.totalBytes -= e.size
		delete(c.entries, key)
	}
}

func (c *responseCache) putLocked(key string, ttl time.Duration, p payload) {
	c.removeLocked(key)
	if p.size > c.maxBytes || c.maxItems < 1 {
		return
	}
	for len(c.entries) >= c.maxItems || c.totalBytes+p.size > c.maxBytes {
		oldest := ""
		for k, e := range c.entries {
			if oldest == "" || e.lastUsed.Before(c.entries[oldest].lastUsed) {
				oldest = k
			}
		}
		c.removeLocked(oldest)
	}
	now := c.now()
	c.entries[key] = &cacheEntry{payload: p, expiresAt: now.Add(ttl), lastUsed: now}
	c.totalBytes += p.size
}
