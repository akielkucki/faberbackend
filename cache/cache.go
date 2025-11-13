package cache

import (
	"faberApi/db"
	"faberApi/types"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type CacheItem struct {
	Data      []types.Car
	ExpiresAt time.Time
}

var (
	carCache = make(map[string]CacheItem)
	cacheMux = sync.RWMutex{}
	// Add these stats variables
	cacheHits   int64
	cacheMisses int64
)

func getCarsFromCache(key string) ([]types.Car, bool) {
	cacheMux.RLock()
	defer cacheMux.RUnlock()

	if item, exists := carCache[key]; exists && time.Now().Before(item.ExpiresAt) {
		return item.Data, true
	}
	return nil, false
}

func setCarsCache(key string, cars []types.Car, duration time.Duration) {
	cacheMux.Lock()
	defer cacheMux.Unlock()

	carCache[key] = CacheItem{
		Data:      cars,
		ExpiresAt: time.Now().Add(duration),
	}
}

func InvalidateCache(key string) {
	cacheMux.Lock()
	defer cacheMux.Unlock()
	delete(carCache, key)
}

func ClearAllCache() {
	cacheMux.Lock()
	defer cacheMux.Unlock()
	carCache = make(map[string]CacheItem)
}

func FindAllCarsWithMemCache() []types.Car {
	// Try to get from cache first
	if cars, found := getCarsFromCache("all_cars"); found {
		atomic.AddInt64(&cacheHits, 1) // Track cache hits
		fmt.Printf(" [CACHE] ")
		return cars
	}

	atomic.AddInt64(&cacheMisses, 1) // Track cache misses

	// Query database if not in cache
	var cars []types.Car
	db.DB.Preload("Images").Find(&cars)

	// Store in cache
	setCarsCache("all_cars", cars, 5*time.Minute)

	return cars
}
func GetCacheSize() int {
	cacheMux.RLock()
	defer cacheMux.RUnlock()
	return len(carCache)
}

func GetHitRate() float64 {
	hits := atomic.LoadInt64(&cacheHits)
	misses := atomic.LoadInt64(&cacheMisses)
	total := hits + misses

	if total == 0 {
		return 0.0
	}

	return float64(hits) / float64(total) * 100
}

func GetLastUpdate(key string) string {
	cacheMux.RLock()
	defer cacheMux.RUnlock()

	if item, exists := carCache[key]; exists {
		lastUpdate := item.ExpiresAt.Add(-5 * time.Minute) // Subtract TTL to get creation time
		return lastUpdate.Format(time.RFC3339)
	}

	return "never"
}
