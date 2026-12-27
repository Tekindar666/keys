package main

import (
	"database/sql"
	"maps"
	"path/filepath"
	"testing"
	"time"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func readKey(t *testing.T, db *sql.DB, keycode int64) (presses int, since string) {
	t.Helper()
	err := db.QueryRow("SELECT presses, counting_since FROM keys WHERE keycode = ?", keycode).Scan(&presses, &since)
	if err != nil {
		t.Fatal(err)
	}
	return presses, since
}

func TestSaveCountsAddsUp(t *testing.T) {
	db := testDB(t)
	if err := saveCounts(db, map[int64]int{0: 3, 49: 2}); err != nil {
		t.Fatal(err)
	}
	if err := saveCounts(db, map[int64]int{0: 4}); err != nil {
		t.Fatal(err)
	}

	if got, _ := readKey(t, db, 0); got != 7 {
		t.Errorf("a presses = %d, want 7", got)
	}
	if got, _ := readKey(t, db, 49); got != 2 {
		t.Errorf("space presses = %d, want 2", got)
	}
}

func TestSaveCountsCountingSince(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec("INSERT INTO keys (keycode, presses, counting_since) VALUES (0, 1, '2025-01-01')"); err != nil {
		t.Fatal(err)
	}
	if err := saveCounts(db, map[int64]int{0: 1, 96: 1}); err != nil {
		t.Fatal(err)
	}

	if _, since := readKey(t, db, 0); since != "2025-01-01" {
		t.Errorf("existing key counting_since = %q, want unchanged", since)
	}
	today := time.Now().Format(time.DateOnly)
	if _, since := readKey(t, db, 96); since != today {
		t.Errorf("new key counting_since = %q, want %q", since, today)
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec("INSERT INTO keys (keycode, finger_id, counting_since) VALUES (0, 99, '2025-01-01')")
	if err == nil {
		t.Fatal("insert with unknown finger_id succeeded, want foreign key error")
	}
}

func TestFlushMergesBackOnError(t *testing.T) {
	db := testDB(t)
	c := newCounter()
	c.add(0)
	db.Close()

	if err := c.flush(db); err == nil {
		t.Fatal("flush on closed db succeeded, want error")
	}
	c.add(0)

	got := c.take()
	want := map[int64]int{0: 2}
	if !maps.Equal(got, want) {
		t.Fatalf("pending after failed flush = %v, want %v", got, want)
	}
}

func TestFlushSaves(t *testing.T) {
	db := testDB(t)
	c := newCounter()
	c.add(0)
	c.add(0)

	if err := c.flush(db); err != nil {
		t.Fatal(err)
	}
	if got, _ := readKey(t, db, 0); got != 2 {
		t.Errorf("presses = %d, want 2", got)
	}
	if got := c.take(); len(got) != 0 {
		t.Errorf("pending after flush = %v, want empty", got)
	}
}
