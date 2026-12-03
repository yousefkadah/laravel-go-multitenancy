package database

import (
	"sync"
	"time"

	"go.laravel.com/db"
)

// Connections keeps tenant connection pools open between requests, at most
// a fixed number at once: when another tenant needs a pool, the least
// recently used one closes.
type Connections struct {
	mu    sync.Mutex
	max   int
	pools map[string]*pool
}

type pool struct {
	conn   *db.DB
	tenant string
	used   time.Time
}

// NewConnections returns a cache of at most max pools.
func NewConnections(max int) *Connections {
	return &Connections{max: max, pools: map[string]*pool{}}
}

// Get returns the pool cached under key, or opens it with open and caches
// it for tenant.
func (c *Connections) Get(key, tenant string, open func() (*db.DB, error)) (*db.DB, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.pools[key]; ok {
		p.used = time.Now()
		return p.conn, nil
	}
	conn, err := open()
	if err != nil {
		return nil, err
	}
	if len(c.pools) >= c.max {
		c.evictOldest()
	}
	c.pools[key] = &pool{conn: conn, tenant: tenant, used: time.Now()}

	return conn, nil
}

// evictOldest closes the least recently used pool after a grace period, so
// requests still using it can finish.
func (c *Connections) evictOldest() {
	var oldest string
	for key, p := range c.pools {
		if oldest == "" || p.used.Before(c.pools[oldest].used) {
			oldest = key
		}
	}
	if p, ok := c.pools[oldest]; ok {
		delete(c.pools, oldest)
		time.AfterFunc(time.Minute, func() { _ = p.conn.Close() })
	}
}

// Len returns how many pools are open.
func (c *Connections) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.pools)
}

// Forget closes every pool of tenant, such as after its database is
// deleted.
func (c *Connections) Forget(tenant string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, p := range c.pools {
		if p.tenant == tenant {
			delete(c.pools, key)
			_ = p.conn.Close()
		}
	}
}

// Close closes every pool.
func (c *Connections) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, p := range c.pools {
		delete(c.pools, key)
		_ = p.conn.Close()
	}
}
