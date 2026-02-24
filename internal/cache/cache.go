package cache

import (
	"reindexer-service/internal/models"
	"sync"
	"time"
)

type CacheItem struct {
	Document  *models.DocumentResponse
	ExpiresAt time.Time
}

type DocumentCache struct {
	items map[string]CacheItem
	mu    sync.RWMutex
	ttl   time.Duration
}

func NewDocumentCache(ttlMinutes int) *DocumentCache {
	cache := &DocumentCache{
		items: make(map[string]CacheItem),
		ttl:   time.Duration(ttlMinutes) * time.Minute,
	}

	// Запускаем горутину для очистки устаревших записей
	go cache.cleanup()

	return cache
}

func (c *DocumentCache) Set(id string, document *models.DocumentResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[id] = CacheItem{
		Document:  document,
		ExpiresAt: time.Now().Add(c.ttl),
	}
}

func (c *DocumentCache) Get(id string) (*models.DocumentResponse, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[id]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.ExpiresAt) {
		go c.Delete(id)
		return nil, false
	}

	return item.Document, true
}

func (c *DocumentCache) Delete(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, id)
}

func (c *DocumentCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]CacheItem)
}

func (c *DocumentCache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for id, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, id)
			}
		}
		c.mu.Unlock()
	}
}
