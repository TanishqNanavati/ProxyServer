package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type ReverseProxy struct {
	target           *url.URL
	proxy            *httputil.ReverseProxy
	cache            *Cache
	cacheTTL         time.Duration
	cacheableStatus  map[int]bool
	maxCacheSize     int64
	currentCacheSize int64
}

func NewReverseProxy(targetURL string, cacheTTL time.Duration, maxCacheSize int64) (*ReverseProxy, error) {
	url, err := url.Parse(targetURL)

	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(url)

	originalDirector := proxy.Director

	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = url.Host
	}

	cacheableStatus := map[int]bool{
		http.StatusOK:               true,
		http.StatusMovedPermanently: true,
		http.StatusFound:            true,
		http.StatusNotModified:      true,
	}

	return &ReverseProxy{
		target:           url,
		proxy:            proxy,
		cache:            NewCache(),
		cacheTTL:         cacheTTL,
		cacheableStatus:  cacheableStatus,
		maxCacheSize:     maxCacheSize,
		currentCacheSize: 0,
	}, nil
}

func (p *ReverseProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// only cache get and head request
	if r.Method != "GET" && r.Method != "HEAD" {
		// sending request directly to upstream server to return response directly to client without caching it
		p.proxy.ServeHTTP(w, r)
		return
	}

	key := GenerateCacheKey(r)

	// if entry is already present in cache

	if entry, found := p.cache.Get(key); found {
		log.Printf("Cache hit: %s %s", r.Method, r.URL.Path)

		// setting response headers
		w.Header().Set("Content-Type", entry.ContentType)
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("X-Cache-Age", time.Since(entry.TimeStamp).String())

		w.WriteHeader(entry.StatusCode)
		w.Write(entry.Response)

		return
	}

	log.Printf("Cache miss: %s %s", r.Method, r.URL.Path)

	responseBuffer := &bytes.Buffer{}
	responseWriter := &ResponseCapturer{
		ResponseWriter: w,
		Buffer:         responseBuffer,
		StatusCode:     http.StatusOK,
	}

	responseWriter.Header().Set("X-Cache", "MISS")
	p.proxy.ServeHTTP(responseWriter, r)

	// If status is cacheable, store in cache
	if p.cacheableStatus[responseWriter.StatusCode] {
		p.cache.Set(key, CacheEntry{
			Response:    responseBuffer.Bytes(),
			ContentType: responseWriter.Header().Get("Content-Type"),
			StatusCode:  responseWriter.StatusCode,
			TimeStamp:   time.Now(),
			Expiry:      time.Now().Add(p.cacheTTL),
		}, p)
	}
}
