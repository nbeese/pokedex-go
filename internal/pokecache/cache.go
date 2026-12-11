package pokecache

type Cache struct {
	CacheData map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		CacheData: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.CacheData[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	_, ok := c.CacheData[key]
	if !ok {
		return nil, false
	}
	return c.CacheData[key], true
}
