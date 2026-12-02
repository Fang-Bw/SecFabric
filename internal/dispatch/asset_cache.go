package dispatch

import (
	"container/list"
	"context"
	"maps"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

const assetCacheCapacity = 10000
const assetCacheTTL = 60 * time.Second

type assetLookup struct {
	fields map[string]any
	hit    bool
	code   string
	failed bool
}
type assetCacheEntry struct {
	key     string
	value   assetLookup
	expires time.Time
}

// FIFO by insertion time, not access time; reads never extend freshness.
// Values contain only validated asset fields and are immutable after insertion.
type assetCache struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	oldest  list.List
}

func newAssetCache() *assetCache { return &assetCache{entries: make(map[string]*list.Element)} }
func (c *assetCache) get(key string, now time.Time) (assetLookup, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return assetLookup{}, false
	}
	value := entry.Value.(assetCacheEntry)
	if !now.Before(value.expires) {
		c.remove(entry)
		return assetLookup{}, false
	}
	return value.value, true
}
func (c *assetCache) put(key string, value assetLookup, now time.Time) {
	if value.failed {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing := c.entries[key]; existing != nil {
		c.remove(existing)
	}
	for len(c.entries) >= assetCacheCapacity {
		c.remove(c.oldest.Front())
	}
	c.entries[key] = c.oldest.PushBack(assetCacheEntry{key: key, value: value, expires: now.Add(assetCacheTTL)})
}
func (c *assetCache) remove(entry *list.Element) {
	delete(c.entries, entry.Value.(assetCacheEntry).key)
	c.oldest.Remove(entry)
}

type assetRequestKey struct{}
type assetRequest struct {
	mu      sync.Mutex
	results map[string]assetLookup
}

func withAssetRequest(ctx context.Context) context.Context {
	return context.WithValue(ctx, assetRequestKey{}, &assetRequest{results: make(map[string]assetLookup)})
}

// Resolve authorization and revisions for every enrichment, including cache
// hits. Never trust the principal snapshot carried by an HTTP or recovery job.
func (s *Service) assetIdentity(ctx context.Context, devices []model.Device) (string, []model.Device, error) {
	ids := make([]int64, 0, len(devices))
	for _, d := range devices {
		ids = append(ids, d.ID)
	}
	var identity string
	var current []model.Device
	err := s.auth.WithActor(ctx, rbac.QueryExecute, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		current, err = query.Select(tx, p.Scope, query.Selector{DeviceIDs: ids})
		if err != nil {
			return err
		}
		kind, id := "user", p.UserID
		if p.Kind == rbac.KindToken {
			kind, id = rbac.KindToken, p.TokenID
		}
		identity = hashValue([]any{kind, id, p.UserID})
		return nil
	})
	return identity, current, err
}
func assetLookupKey(identity string, devices []model.Device, input map[string]any) string {
	revisions := make([]any, 0, len(devices))
	// query.Select always orders by ID, so equivalent selector sets share a key.
	for _, d := range devices {
		revisions = append(revisions, []any{d.ID, d.UpdatedAt, d.PackageName, d.PackageVersion})
	}
	return hashValue([]any{identity, revisions, input})
}
func (s *Service) cachedAsset(ctx context.Context, key string, ids []int64, input map[string]any) assetLookup {
	request, _ := ctx.Value(assetRequestKey{}).(*assetRequest)
	if request == nil {
		return s.fetchAsset(ctx, ids, input)
	}
	request.mu.Lock()
	defer request.mu.Unlock()
	if value, ok := request.results[key]; ok {
		return value
	}
	if value, ok := s.assets.get(key, s.now()); ok {
		request.results[key] = value
		return value
	}
	value := s.fetchAsset(ctx, ids, input)
	request.results[key] = value
	s.assets.put(key, value, s.now())
	return value
}
func (s *Service) fetchAsset(ctx context.Context, ids []int64, input map[string]any) assetLookup {
	response, err := s.query.Execute(ctx, query.Request{Capability: "asset.lookup", Selector: query.Selector{DeviceIDs: ids}, Input: input, Limit: 100})
	value := assetLookup{fields: map[string]any{}}
	if err != nil {
		value.failed = true
		value.code = "SF_ASSET_LOOKUP_FAILED"
		return value
	}
	for _, result := range response.Results {
		if result.Status != "ok" {
			value.failed = true
			continue
		}
		if !value.hit {
			value.hit = enrichResult(value.fields, result)
		}
	}
	if !value.hit && value.failed {
		value.code = "SF_ASSET_LOOKUP_FAILED"
	}
	return value
}
func applyAsset(row map[string]any, value assetLookup) (bool, string) {
	maps.Copy(row, value.fields)
	return value.hit, value.code
}
