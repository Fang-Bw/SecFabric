package dataquery

import (
	"encoding/json"
	"sync"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/google/uuid"
)

type cache struct {
	mu      sync.Mutex
	entries map[string]*session
	options Options
	clock   uint64
}

func newCache(o Options) *cache { return &cache{entries: map[string]*session{}, options: o.defaults()} }
func (c *cache) expire() {
	now := c.options.Now()
	for id, s := range c.entries {
		if !now.Before(s.Created.Add(c.options.SessionTTL)) {
			delete(c.entries, id)
		}
	}
}
func (c *cache) put(s *session) (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", auth.SafeError(err)
	}
	s.bytes = len(b)
	if len(s.Rows) > c.options.MaxSessionRows || s.bytes > c.options.MaxSessionBytes {
		return "", metastore.Error(413, "SF_DATA_SESSION_LIMIT", "Search exceeds the session cache budget")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expire()
	for {
		count, rows, bytes := c.usage(s.Owner)
		if count < c.options.MaxSessionsPerUser && rows+len(s.Rows) <= c.options.MaxSessionRows && bytes+s.bytes <= c.options.MaxSessionBytes {
			break
		}
		c.evict(s.Owner, count >= c.options.MaxSessionsPerUser)
	}
	id := uuid.NewString()
	c.clock++
	s.used = c.clock
	s.Created = c.options.Now()
	c.entries[id] = s
	return id, nil
}
func (c *cache) usage(owner int64) (int, int, int) {
	count, rows, bytes := 0, 0, 0
	for _, s := range c.entries {
		if s.Owner == owner {
			count++
		}
		rows += len(s.Rows)
		bytes += s.bytes
	}
	return count, rows, bytes
}
func (c *cache) evict(owner int64, onlyOwner bool) {
	id := ""
	oldest := ^uint64(0)
	for key, s := range c.entries {
		if onlyOwner && s.Owner != owner {
			continue
		}
		if s.used < oldest {
			id = key
			oldest = s.used
		}
	}
	delete(c.entries, id)
}
func (c *cache) get(owner int64, id string) (*session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expire()
	s := c.entries[id]
	if s == nil || s.Owner != owner {
		return nil, auth.NotFound()
	}
	c.clock++
	s.used = c.clock
	return s, nil
}
