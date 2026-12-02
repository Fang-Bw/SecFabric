package dispatch

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestR28aAssetCacheCapacityEvictsOldestAndDoesNotExtendTTL(t *testing.T) {
	cache := newAssetCache()
	now := time.Now()
	for i := 0; i < 10000; i++ {
		cache.put(fmt.Sprint(i), assetLookup{hit: true}, now)
	}
	_, ok := cache.get("0", now.Add(59*time.Second))
	require.True(t, ok)
	cache.put("new", assetLookup{hit: true}, now.Add(time.Second))
	_, ok = cache.get("0", now)
	require.False(t, ok, "reads must not move the oldest insertion")
	_, ok = cache.get("1", now)
	require.True(t, ok)
	require.Len(t, cache.entries, 10000)
	_, ok = cache.get("1", now.Add(time.Minute))
	require.False(t, ok)
	_, ok = cache.get("new", now.Add(time.Minute))
	require.True(t, ok)
	cache.put("failure", assetLookup{failed: true}, now)
	_, ok = cache.get("failure", now)
	require.False(t, ok)
}
func TestR28aAssetCacheConcurrentAccess(t *testing.T) {
	cache := newAssetCache()
	now := time.Now()
	var group sync.WaitGroup
	for i := 0; i < 16; i++ {
		group.Add(1)
		go func(id int) {
			defer group.Done()
			for j := 0; j < 1000; j++ {
				key := fmt.Sprintf("%d-%d", id, j)
				cache.put(key, assetLookup{fields: map[string]any{"asset.owner": "synthetic"}, hit: true}, now)
				cache.get(key, now)
				cache.get("expired", now.Add(time.Minute))
			}
		}(i)
	}
	group.Wait()
	require.Len(t, cache.entries, 10000)
}
