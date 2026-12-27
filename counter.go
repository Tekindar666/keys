package main

import (
	"database/sql"
	"sync"
)

type counter struct {
	mu      sync.Mutex
	pending map[int64]int
}

func newCounter() *counter {
	return &counter{
		pending: make(map[int64]int),
	}
}

func (c *counter) add(code int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending[code]++
}

func (c *counter) take() map[int64]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	tmp := c.pending
	c.pending = make(map[int64]int)
	return tmp
}

func (c *counter) merge(batch map[int64]int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for code, n := range batch {
		c.pending[code] += n
	}
}

func (c *counter) flush(db *sql.DB) error {
	batch := c.take()
	if err := saveCounts(db, batch); err != nil {
		c.merge(batch)
		return err
	}
	return nil
}
