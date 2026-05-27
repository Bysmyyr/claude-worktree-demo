package stringutils

import (
	"fmt"
	"testing"
)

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
	var got string
	Try(func() {
		got = Repeat("ab", 3)
	}).Catch(func(err error) {
		t.Fatalf("unexpected error: %v", err)
	})
	if got != "ababab" {
		t.Errorf("Repeat(\"ab\", 3) = %q, want %q", got, "ababab")
	}

	panicked := false
	Try(func() {
		Repeat("ab", -1)
	}).Catch(func(err error) {
		panicked = true
	})
	if !panicked {
		t.Error("Repeat with negative n should panic")
	}
}

func TestTryCatch(t *testing.T) {
	// No panic — Catch should not be called.
	called := false
	Try(func() {}).Catch(func(err error) { called = true })
	if called {
		t.Error("Catch should not be called when no panic occurred")
	}

	// Panic with error — Catch must receive it.
	var caught error
	Try(func() {
		panic(fmt.Errorf("boom"))
	}).Catch(func(err error) {
		caught = err
	})
	if caught == nil || caught.Error() != "boom" {
		t.Errorf("expected caught error 'boom', got %v", caught)
	}

	// Panic with non-error value — Catch must receive a wrapped error.
	var wrapped error
	Try(func() {
		panic("string panic")
	}).Catch(func(err error) {
		wrapped = err
	})
	if wrapped == nil {
		t.Error("expected wrapped error for non-error panic")
	}
}

func TestGoSafe(t *testing.T) {
	errCh := make(chan error, 1)

	// Normal completion — nil sent.
	GoSafe(func() {}, errCh)
	if err := <-errCh; err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	// Panicking goroutine — error forwarded via channel.
	GoSafe(func() {
		panic(fmt.Errorf("goroutine boom"))
	}, errCh)
	if err := <-errCh; err == nil || err.Error() != "goroutine boom" {
		t.Errorf("expected 'goroutine boom', got %v", err)
	}
}
