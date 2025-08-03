package main

import (
	"testing"
);

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		for i := range c.expected {
			if len(actual) < len(c.expected) {
				t.Errorf("Output is less than expected. Expected: %v, Actual: %v", c.expected, actual)
				break
			}
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			if word != expectedWord {
				t.Errorf("Output does not match expected, output: %s, expected: %s", word, expectedWord)
			}
		}
	}
}
