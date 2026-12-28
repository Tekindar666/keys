package main

import "testing"

func TestLoadStats(t *testing.T) {
	db := testDB(t)
	// a and s: left pinky and left ring, keypad 0: unmapped
	if err := saveCounts(db, map[int64]int{0x00: 5, 0x01: 3, 0x52: 2}); err != nil {
		t.Fatal(err)
	}

	s, err := loadStats(db)
	if err != nil {
		t.Fatal(err)
	}

	if s.total != 10 || s.unmapped != 2 {
		t.Errorf("total, unmapped = %d, %d, want 10, 2", s.total, s.unmapped)
	}

	if len(s.keys) != 3 || s.keys[0].name != "a" || s.keys[0].finger != "left pinky" || s.keys[0].presses != 5 {
		t.Errorf("keys = %+v, want a (left pinky, 5) first of 3", s.keys)
	}
	if last := s.keys[2]; last.name != "keypad 0" || last.finger != "" {
		t.Errorf("last key = %+v, want keypad 0 with no finger", last)
	}

	if len(s.fingers) != len(fingerNames) {
		t.Fatalf("fingers = %d rows, want %d", len(s.fingers), len(fingerNames))
	}
	if f := s.fingers[0]; f.name != "left pinky" || f.presses != 5 {
		t.Errorf("first finger = %+v, want left pinky with 5", f)
	}
	if f := s.fingers[1]; f.name != "left ring" || f.presses != 3 {
		t.Errorf("second finger = %+v, want left ring with 3", f)
	}
	if f := s.fingers[9]; f.name != "right pinky" || f.presses != 0 {
		t.Errorf("last finger = %+v, want right pinky with 0", f)
	}
}

func TestLoadStatsEmpty(t *testing.T) {
	s, err := loadStats(testDB(t))
	if err != nil {
		t.Fatal(err)
	}
	if s.total != 0 || len(s.keys) != 0 || s.since != "" {
		t.Errorf("empty stats = %+v", s)
	}
}

func TestBar(t *testing.T) {
	tests := []struct {
		n, most int
		want    string
	}{
		{10, 10, "█████"},
		{5, 10, "██   "},
		{0, 10, "     "},
		{0, 0, "     "},
	}
	for _, tt := range tests {
		if got := bar(tt.n, tt.most, 5); got != tt.want {
			t.Errorf("bar(%d, %d, 5) = %q, want %q", tt.n, tt.most, got, tt.want)
		}
	}
}
