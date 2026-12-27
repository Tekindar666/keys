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

const upsertPresses = `
INSERT INTO keys (keycode, presses, counting_since)
VALUES (?, ?, date('now', 'localtime'))
ON CONFLICT (keycode) DO UPDATE SET presses = presses + excluded.presses
`

func openDB(path string) (*sql.DB, error) {
	// A PRAGMA only applies to one connection, and database/sql keeps a pool,
	// so foreign keys are turned on through the DSN for every connection.
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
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
		if _, err := stmt.Exec(keycode, presses); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
