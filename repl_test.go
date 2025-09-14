package main

import (
	"testing"
)

// Test Function for cleanInput
func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  ",
			expected: []string{},
		},
		{
			input:    "  hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  HellO  World  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(c.expected) != len(actual) {
			t.Errorf("expected length %d, got %d", len(c.expected), len(actual))
			continue
		}

		for i := range actual {
			if c.expected[i] != actual[i] {
				t.Errorf("expected %q, got %q", c.expected[i], actual[i])
			}
		}
	}
}
