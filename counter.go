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
	c.pending[code]++
	c.mu.Unlock()
}

func (c *counter) take() map[int64]int {
	c.mu.Lock()
	tmp := c.pending
	c.pending = make(map[int64]int)
	defer c.mu.Unlock()
	return tmp
}

func (c *counter) flush(db *sql.DB) error {
	m := c.take()
	err := saveCounts(db, m)
	if err != nil {
		return err
	}
	return nil
}
