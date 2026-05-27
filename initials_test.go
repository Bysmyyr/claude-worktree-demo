package stringutils

import "testing"

func TestInitials(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"John Doe", "JD"},
		{"alice", "A"},
		{"mary ann evans", "MAE"},
		{"", ""},
		{"  ", ""},
		{"  extra   spaces  ", "ES"},
	}
	for _, tc := range tests {
		got := Initials(tc.input)
		if got != tc.want {
			t.Errorf("Initials(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
