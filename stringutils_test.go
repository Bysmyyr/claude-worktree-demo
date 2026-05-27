package stringutils

import "testing"

func TestTruncate(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{"shorter than n", "hi", 5, "hi"},
		{"equal to n", "hello", 5, "hello"},
		{"longer than n", "hello world", 8, "hello..."},
		{"unicode", "héllo wörld", 8, "héllo..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.s, tt.n)
			if got != tt.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.s, tt.n, got, tt.want)
			}
		})
	}
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"", 0},
		{"   ", 0},
		{"hello", 1},
		{"hello world", 2},
		{"  hello   world  ", 2},
	}
	for _, tt := range tests {
		got := CountWords(tt.s)
		if got != tt.want {
			t.Errorf("CountWords(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}

func TestRepeat(t *testing.T) {
	got, err := Repeat("ab", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ababab" {
		t.Errorf("Repeat(\"ab\", 3) = %q, want %q", got, "ababab")
	}

	if _, err := Repeat("ab", -1); err == nil {
		t.Error("Repeat with negative n should return an error")
	}
}
