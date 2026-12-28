package main

import "testing"

func TestFingerByKeyUsesKnownNames(t *testing.T) {
	known := make(map[string]bool)
	for _, name := range keyNames {
		known[name] = true
	}
	for name, f := range fingerByKey {
		if !known[name] {
			t.Errorf("fingerByKey has %q, which isn't in keyNames", name)
		}
		if _, ok := fingerNames[f]; !ok {
			t.Errorf("fingerByKey[%q] = %d, which has no name", name, f)
		}
	}
}

func TestKeyFinger(t *testing.T) {
	tests := []struct {
		code int64
		want finger
	}{
		{0x00, leftPinky},  // a
		{0x26, rightIndex}, // j
		{0x31, rightThumb}, // space
		{0x12, leftRing},   // 1, from the Number layer
		{0x52, unmapped},   // keypad 0
		{999, unmapped},
	}
	for _, tt := range tests {
		if got := keyFinger(tt.code); got != tt.want {
			t.Errorf("keyFinger(%#x) = %d, want %d", tt.code, got, tt.want)
		}
	}
}
