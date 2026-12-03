package pokecache

type Cache struct {
	data map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	if c.data == nil {
		c.data = make(map[string][]byte)
	}

	copied := make([]byte, len(val))
	copy(copied, val)

	c.data[key] = copied
}

func (c *Cache) Get(key string) ([]byte, bool) {
	val, ok := c.data[key]
	return val, ok
}
