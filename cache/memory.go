package cache

import (
	"sync"
	"time"
)

// Memory struct contains *memcache.Client
type Memory struct {
	mu   sync.RWMutex
	data map[string]*data
}

type data struct {
	Data    interface{}
	Expired time.Time
}

// NewMemory create new memcache
func NewMemory() *Memory {
	return &Memory{
		data: map[string]*data{},
	}
}

// Get return cached value
func (mem *Memory) Get(key string) interface{} {
	mem.mu.RLock()
	ret, ok := mem.data[key]
	mem.mu.RUnlock()

	if !ok {
		return nil
	}
	if ret.Expired.Before(time.Now()) {
		mem.deleteKey(key)
		return nil
	}
	return ret.Data
}

// IsExist check value exists in memcache.
func (mem *Memory) IsExist(key string) bool {
	mem.mu.RLock()
	ret, ok := mem.data[key]
	mem.mu.RUnlock()

	if !ok {
		return false
	}
	if ret.Expired.Before(time.Now()) {
		mem.deleteKey(key)
		return false
	}
	return true
}

// Set cached value with key and expire time.
func (mem *Memory) Set(key string, val interface{}, timeout time.Duration) (err error) {
	mem.mu.Lock()
	defer mem.mu.Unlock()

	mem.data[key] = &data{
		Data:    val,
		Expired: time.Now().Add(timeout),
	}
	return nil
}

// Delete delete value in memcache.
func (mem *Memory) Delete(key string) error {
	mem.deleteKey(key)
	return nil
}

// deleteKey
func (mem *Memory) deleteKey(key string) {
	mem.mu.Lock()
	defer mem.mu.Unlock()
	if d, ok := mem.data[key]; ok && d.Expired.Before(time.Now()) {
		delete(mem.data, key)
	}
}
