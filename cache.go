package main

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
)

// each entry in cache

type CacheEntry struct {
	Response    []byte
	ContentType string
	StatusCode  int
	TimeStamp   time.Time
	Expiry      time.Time
}

// In-Memory Cache

type Cache struct {
	enteries map[string]CacheEntry
	mutex    sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		enteries: make(map[string]CacheEntry),
	}
}

// retreiving a cached response

func (c *Cache) Get(key string) (CacheEntry, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	entry, found := c.enteries[key]

	if !found {
		return CacheEntry{}, false
	}

	if time.Now().After(entry.Expiry) {
		return CacheEntry{}, false
	}

	return entry, true
}

// add a response to cache

func (c *Cache) Set(key string, entry CacheEntry, proxy *ReverseProxy) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if oldEntry, exists := c.enteries[key]; exists {
		proxy.currentCacheSize -= int64(len(oldEntry.Response))
	}

	// to check if exceed max cache size
	newSize := proxy.currentCacheSize + int64(len(entry.Response))

	if proxy.maxCacheSize > 0 && newSize > proxy.maxCacheSize {
		// remove oldest entries

		var keysToRemove []string
		var sizeToFree int64

		sizeToFree = newSize - proxy.maxCacheSize + 1024*1024 // Free an extra MB for headroom

		var entries []struct {
			key       string
			timestamp time.Time
			size      int64
		}

		for k, v := range c.enteries {
			entries = append(entries, struct {
				key       string
				timestamp time.Time
				size      int64
			}{
				k, v.TimeStamp, int64(len(v.Response))})
		}

		// sort by timestamp --> oldest first
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].timestamp.Before(entries[j].timestamp)
		})

		var freedSize int64

		for _, entry := range entries {
			if freedSize >= sizeToFree {
				break
			}
			keysToRemove = append(keysToRemove, entry.key)
			freedSize += entry.size
		}

		// remove entries

		for _, k := range keysToRemove {
			oldSize := int64(len(c.enteries[k].Response))
			delete(c.enteries, k)
			proxy.currentCacheSize -= oldSize
		}

		log.Printf("Cache eviction: removed %d entries, freed %d bytes", len(keysToRemove), freedSize)
	}

	c.enteries[key] = entry
	proxy.currentCacheSize += int64(len(entry.Response))

	return true
}

// generating a unique key

func GenerateCacheKey(r *http.Request) string {
	// starting with method and url
	key := r.Method + r.URL.String()

	// adding relevant headers that might affect response content
	acceptEncoding := r.Header.Get("Accept-Encoding")
	if acceptEncoding != "" {
		key += "Accept-Encoding:" + acceptEncoding
	}

	acceptLanguage := r.Header.Get("Accept-Language")
	if acceptLanguage != "" {
		key += "Accept-Language:" + acceptLanguage
	}

	hasher := sha256.New()
	hasher.Write([]byte(key))
	return hex.EncodeToString(hasher.Sum(nil))
}

// Adding a function to clean expired enteries

func (c *Cache) CleanExpired(proxy *ReverseProxy) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()

	var freedSize int64
	count := 0

	for k, v := range c.enteries {
		if now.After(v.Expiry) {
			freedSize += int64(len(v.Response))
			delete(c.enteries, k)
			count++
		}
	}

	proxy.currentCacheSize -= freedSize

	if count > 0 {
		log.Printf("Cache cleanup: removed %d expired entries, freed %d bytes", count, freedSize)
	}
}
