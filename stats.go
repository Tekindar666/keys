package main

import "database/sql"

type keyCount struct {
	name    string
	finger  string
	presses int
}

type fingerCount struct {
	name    string
	presses int
}

type stats struct {
	keys     []keyCount
	fingers  []fingerCount
	unmapped int
	total    int
	since    string
}

const keyCountsQuery = `
SELECT k.keycode, COALESCE(f.name, ''), k.presses
FROM keys k LEFT JOIN fingers f ON f.id = k.finger_id
ORDER BY k.presses DESC, k.keycode
`

const fingerCountsQuery = `
SELECT f.name, COALESCE(SUM(k.presses), 0)
FROM fingers f LEFT JOIN keys k ON k.finger_id = f.id
GROUP BY f.id
ORDER BY f.id
`

const totalsQuery = `
SELECT
    COALESCE(SUM(presses), 0),
    COALESCE(SUM(CASE WHEN finger_id IS NULL THEN presses END), 0),
    COALESCE(MIN(counting_since), '')
FROM keys
`

func loadStats(db *sql.DB) (stats, error) {
	var s stats

	rows, err := db.Query(keyCountsQuery)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var code int64
		var k keyCount
		if err := rows.Scan(&code, &k.finger, &k.presses); err != nil {
			return s, err
		}
		k.name = keyName(code)
		s.keys = append(s.keys, k)
	}
	if err := rows.Err(); err != nil {
		return s, err
	}

	rows, err = db.Query(fingerCountsQuery)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var f fingerCount
		if err := rows.Scan(&f.name, &f.presses); err != nil {
			return s, err
		}
		s.fingers = append(s.fingers, f)
	}
	if err := rows.Err(); err != nil {
		return s, err
	}

	err = db.QueryRow(totalsQuery).Scan(&s.total, &s.unmapped, &s.since)
	return s, err
}
