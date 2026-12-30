package storage

type blockKey struct {
	filePath   string
	blockIndex uint64
}
type cacheNode struct {
	key        blockKey
	data       []byte
	prev, next *cacheNode
}

type blockCache struct {
	capacity int
	items    map[blockKey]*cacheNode
	head     cacheNode //head.next najskoriji, head.prev najstariji
}

func newBlockCache(capacity int) *blockCache {
	c := &blockCache{capacity: capacity, items: make(map[blockKey]*cacheNode)}
	c.head.prev, c.head.next = &c.head, &c.head
	return c
}

func (c *blockCache) get(key blockKey) ([]byte, bool) {
	node, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.unlink(node)
	c.pushFront(node)
	return append([]byte(nil), node.data...), true
}

func (c *blockCache) put(key blockKey, data []byte) {
	if c.capacity <= 0 {
		return
	}
	if node, ok := c.items[key]; ok {
		node.data = append(node.data[:0], data...)
		c.unlink(node)
		c.pushFront(node)
		return
	}
	if len(c.items) >= c.capacity {
		oldest := c.head.prev
		c.unlink(oldest)
		delete(c.items, oldest.key)
	}
	node := &cacheNode{key: key, data: append([]byte(nil), data...)}
	c.items[key] = node
	c.pushFront(node)
}

func (c *blockCache) contains(key blockKey) bool {
	_, ok := c.items[key]
	return ok
}

func (c *blockCache) remove(key blockKey) {
	if node, ok := c.items[key]; ok {
		c.unlink(node)
		delete(c.items, key)
	}
}

func (c *blockCache) unlink(node *cacheNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (c *blockCache) pushFront(node *cacheNode) {
	node.prev, node.next = &c.head, c.head.next
	c.head.next.prev = node
	c.head.next = node
}
