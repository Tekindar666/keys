package main

import "testing"

func TestKeyName(t *testing.T) {
	tests := []struct {
		code int64
		want string
	}{
		{0x00, "a"},
		{0x31, "space"},
		{0x38, "shift"},
		{0x7E, "up"},
		{999, "key 999"},
	}
	for _, tt := range tests {
		if got := keyName(tt.code); got != tt.want {
			t.Errorf("keyName(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}
