package pokecache

import "time"

func (c Cache) Add(key string, value []byte) {
	defer c.mux.Unlock()
	c.mux.Lock()
	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}

func (c Cache) Get(key string) ([]byte, bool) {
	value, exist := c.cache[key]
	if !exist {
		return []byte{}, exist
	}
	return value.val, exist
}

func (c Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now(), interval)
	}

}

func (c Cache) reap(now time.Time, last time.Duration) {
	for key, value := range c.cache {
		if value.createdAt.Before(now.Add(-last)) {
			defer c.mux.Unlock()
			c.mux.Lock()
			delete(c.cache, key)
		}
	}
}
