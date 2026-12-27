package main

import (
	"maps"
	"sync"
	"testing"
)

func TestCounterAddTake(t *testing.T) {
	c := newCounter()
	c.add(0)
	c.add(0)
	c.add(49)

	got := c.take()
	want := map[int64]int{0: 2, 49: 1}
	if !maps.Equal(got, want) {
		t.Fatalf("take() = %v, want %v", got, want)
	}
	if got := c.take(); len(got) != 0 {
		t.Fatalf("second take() = %v, want empty", got)
	}
}

func TestCounterMergeAdds(t *testing.T) {
	c := newCounter()
	c.add(0)
	c.merge(map[int64]int{0: 3, 1: 2})

	got := c.take()
	want := map[int64]int{0: 4, 1: 2}
	if !maps.Equal(got, want) {
		t.Fatalf("take() = %v, want %v", got, want)
	}
}

func TestCounterConcurrentAdd(t *testing.T) {
	c := newCounter()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 100 {
				c.add(0)
			}
		})
	}
	wg.Wait()

	if got := c.take()[0]; got != 1000 {
		t.Fatalf("count = %d, want 1000", got)
	}
}
