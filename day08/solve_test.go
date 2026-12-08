package main

import "testing"

func TestExtendPassword_ExtendsByNCharsInReverseStartingAtN(t *testing.T) {
	tests := []struct {
		input    string
		n        int
		expected string
	}{
		{"abcde", 1, "abcdea"},
		{"abcdea", 2, "abcdeacb"},
		{
			"abcdeacbedccaedebcaecdebcaaccdebc",
			8,
			"abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := extendPassword(tt.input, tt.n)
			if got != tt.expected {
				t.Errorf("extendPassword(%q, %d) = %q; want %q",
					tt.input, tt.n, got, tt.expected)
			}
		})
	}
}

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		input    string
		start    int
		length   int
		expected string
	}{
		{"abcde", 60, 8, "dceacbed"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := solvePart1(tt.input, tt.start, tt.length)
			if got != tt.expected {
				t.Errorf("solvePart1(%q, %d, %d) = %q; want %q",
					tt.input, tt.start, tt.length, got, tt.expected)
			}
		})
	}
}
