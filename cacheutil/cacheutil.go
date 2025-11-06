package cacheutil

import (
	"fmt"
	"sync"
	"time"
)

// CacheItem 缓存项
type CacheItem struct {
	Value      interface{}
	Expiration int64 // 过期时间戳，0表示永不过期
}

// IsExpired 检查是否过期
func (item *CacheItem) IsExpired() bool {
	if item.Expiration == 0 {
		return false
	}
	return time.Now().UnixNano() > item.Expiration
}

// Cache 缓存结构
type Cache struct {
	items map[string]*CacheItem
	mu    sync.RWMutex
}

// New 创建新的缓存实例
func New() *Cache {
	cache := &Cache{
		items: make(map[string]*CacheItem),
	}
	
	// 启动清理过期项的goroutine
	go cache.cleanupExpired()
	
	return cache
}

// Set 设置缓存项（永不过期）
func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = &CacheItem{
		Value:      value,
		Expiration: 0,
	}
}

// SetWithTTL 设置带过期时间的缓存项
func (c *Cache) SetWithTTL(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	var expiration int64
	if ttl > 0 {
		expiration = time.Now().Add(ttl).UnixNano()
	}
	
	c.items[key] = &CacheItem{
		Value:      value,
		Expiration: expiration,
	}
}

// Get 获取缓存项
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()
	
	if !exists {
		return nil, false
	}
	
	if item.IsExpired() {
		c.Delete(key)
		return nil, false
	}
	
	return item.Value, true
}

// GetString 获取字符串类型的缓存项
func (c *Cache) GetString(key string) (string, bool) {
	value, exists := c.Get(key)
	if !exists {
		return "", false
	}
	
	if str, ok := value.(string); ok {
		return str, true
	}
	return "", false
}

// GetInt 获取整数类型的缓存项
func (c *Cache) GetInt(key string) (int, bool) {
	value, exists := c.Get(key)
	if !exists {
		return 0, false
	}
	
	if i, ok := value.(int); ok {
		return i, true
	}
	return 0, false
}

// GetFloat64 获取浮点数类型的缓存项
func (c *Cache) GetFloat64(key string) (float64, bool) {
	value, exists := c.Get(key)
	if !exists {
		return 0, false
	}
	
	if f, ok := value.(float64); ok {
		return f, true
	}
	return 0, false
}

// Delete 删除缓存项
func (c *Cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if _, exists := c.items[key]; exists {
		delete(c.items, key)
		return true
	}
	return false
}

// Clear 清空所有缓存项
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*CacheItem)
}

// Keys 获取所有键
func (c *Cache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	keys := make([]string, 0, len(c.items))
	for key, item := range c.items {
		if !item.IsExpired() {
			keys = append(keys, key)
		}
	}
	return keys
}

// Size 获取缓存大小（不包括过期项）
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	count := 0
	for _, item := range c.items {
		if !item.IsExpired() {
			count++
		}
	}
	return count
}

// Has 检查键是否存在
func (c *Cache) Has(key string) bool {
	_, exists := c.Get(key)
	return exists
}

// GetOrSet 获取缓存项，如果不存在则设置默认值
func (c *Cache) GetOrSet(key string, defaultValue interface{}) interface{} {
	if value, exists := c.Get(key); exists {
		return value
	}
	
	c.Set(key, defaultValue)
	return defaultValue
}

// GetOrSetWithTTL 获取缓存项，如果不存在则设置带过期时间的默认值
func (c *Cache) GetOrSetWithTTL(key string, defaultValue interface{}, ttl time.Duration) interface{} {
	if value, exists := c.Get(key); exists {
		return value
	}
	
	c.SetWithTTL(key, defaultValue, ttl)
	return defaultValue
}

// Increment 递增整数值
func (c *Cache) Increment(key string, delta int) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		// 如果不存在或已过期，设置为delta
		c.items[key] = &CacheItem{
			Value:      delta,
			Expiration: 0,
		}
		return delta, nil
	}
	
	if currentValue, ok := item.Value.(int); ok {
		newValue := currentValue + delta
		item.Value = newValue
		return newValue, nil
	}
	
	return 0, fmt.Errorf("值不是整数类型")
}

// Decrement 递减整数值
func (c *Cache) Decrement(key string, delta int) (int, error) {
	return c.Increment(key, -delta)
}

// GetTTL 获取键的剩余过期时间
func (c *Cache) GetTTL(key string) (time.Duration, bool) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()
	
	if !exists {
		return 0, false
	}
	
	if item.Expiration == 0 {
		return 0, true // 永不过期
	}
	
	if item.IsExpired() {
		c.Delete(key)
		return 0, false
	}
	
	remaining := time.Duration(item.Expiration - time.Now().UnixNano())
	return remaining, true
}

// SetTTL 设置键的过期时间
func (c *Cache) SetTTL(key string, ttl time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		return false
	}
	
	if ttl > 0 {
		item.Expiration = time.Now().Add(ttl).UnixNano()
	} else {
		item.Expiration = 0 // 永不过期
	}
	
	return true
}

// cleanupExpired 清理过期项
func (c *Cache) cleanupExpired() {
	ticker := time.NewTicker(time.Minute) // 每分钟清理一次
	defer ticker.Stop()
	
	for range ticker.C {
		c.mu.Lock()
		for key, item := range c.items {
			if item.IsExpired() {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}
// 全局默认缓存实例
var defaultCache = New()

// 全局便捷函数

// Set 设置全局缓存项
func Set(key string, value interface{}) {
	defaultCache.Set(key, value)
}

// SetWithTTL 设置带过期时间的全局缓存项
func SetWithTTL(key string, value interface{}, ttl time.Duration) {
	defaultCache.SetWithTTL(key, value, ttl)
}

// Get 获取全局缓存项
func Get(key string) (interface{}, bool) {
	return defaultCache.Get(key)
}

// GetString 获取字符串类型的全局缓存项
func GetString(key string) (string, bool) {
	return defaultCache.GetString(key)
}

// GetInt 获取整数类型的全局缓存项
func GetInt(key string) (int, bool) {
	return defaultCache.GetInt(key)
}

// GetFloat64 获取浮点数类型的全局缓存项
func GetFloat64(key string) (float64, bool) {
	return defaultCache.GetFloat64(key)
}

// Delete 删除全局缓存项
func Delete(key string) bool {
	return defaultCache.Delete(key)
}

// Clear 清空全局缓存
func Clear() {
	defaultCache.Clear()
}

// Keys 获取全局缓存的所有键
func Keys() []string {
	return defaultCache.Keys()
}

// Size 获取全局缓存大小
func Size() int {
	return defaultCache.Size()
}

// Has 检查全局缓存中键是否存在
func Has(key string) bool {
	return defaultCache.Has(key)
}

// GetOrSet 获取全局缓存项，如果不存在则设置默认值
func GetOrSet(key string, defaultValue interface{}) interface{} {
	return defaultCache.GetOrSet(key, defaultValue)
}

// GetOrSetWithTTL 获取全局缓存项，如果不存在则设置带过期时间的默认值
func GetOrSetWithTTL(key string, defaultValue interface{}, ttl time.Duration) interface{} {
	return defaultCache.GetOrSetWithTTL(key, defaultValue, ttl)
}

// Increment 递增全局缓存中的整数值
func Increment(key string, delta int) (int, error) {
	return defaultCache.Increment(key, delta)
}

// Decrement 递减全局缓存中的整数值
func Decrement(key string, delta int) (int, error) {
	return defaultCache.Decrement(key, delta)
}

// GetTTL 获取全局缓存键的剩余过期时间
func GetTTL(key string) (time.Duration, bool) {
	return defaultCache.GetTTL(key)
}

// SetTTL 设置全局缓存键的过期时间
func SetTTL(key string, ttl time.Duration) bool {
	return defaultCache.SetTTL(key, ttl)
}

// 向后兼容的SimpleCache类型
type SimpleCache = Cache