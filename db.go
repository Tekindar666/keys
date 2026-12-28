package main

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS fingers (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS keys (
    keycode        INTEGER PRIMARY KEY,
    finger_id      INTEGER REFERENCES fingers(id), -- NULL if unmapped
    presses        INTEGER NOT NULL DEFAULT 0,
    counting_since TEXT NOT NULL
);
`

const upsertFinger = `
INSERT INTO fingers (id, name) VALUES (?, ?)
ON CONFLICT (id) DO UPDATE SET name = excluded.name
`

const upsertPresses = `
INSERT INTO keys (keycode, finger_id, presses, counting_since)
VALUES (?, ?, ?, date('now', 'localtime'))
ON CONFLICT (keycode) DO UPDATE SET presses = presses + excluded.presses
`

func openDB(path string) (*sql.DB, error) {
	// A PRAGMA only applies to one connection, and database/sql keeps a pool,
	// so settings go in the DSN to reach every connection. The busy timeout
	// makes the viewer and recorder wait for each other instead of failing.
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}

	if err := initDB(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// initDB makes the database match the Go code. It runs on every start, so
// each step must be safe to repeat.
func initDB(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(schema); err != nil {
		return err
	}

	for f, name := range fingerNames {
		if _, err := tx.Exec(upsertFinger, f, name); err != nil {
			return err
		}
	}

	if _, err := tx.Exec("UPDATE keys SET finger_id = NULL"); err != nil {
		return err
	}
	for code := range keyNames {
		f := keyFinger(code)
		if f == unmapped {
			continue
		}
		if _, err := tx.Exec("UPDATE keys SET finger_id = ? WHERE keycode = ?", f, code); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func saveCounts(db *sql.DB, batch map[int64]int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(upsertPresses)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for keycode, presses := range batch {
		if _, err := stmt.Exec(keycode, keyFinger(keycode).dbValue(), presses); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
