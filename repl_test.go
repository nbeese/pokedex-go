package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  helloworld  ",
			expected: []string{"helloworld"},
		},
		{
			input:    "  a whole sentence even  ",
			expected: []string{"a", "whole", "sentence", "even"},
		},
		{
			input:    "  should work this way also  ",
			expected: []string{"should", "work", "this", "way", "also"},
		},
		{
			input:    "  NOW WITH CAPITAL  ",
			expected: []string{"now", "with", "capital"},
		},
		// add more cases here
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("not same length. actual = %d, expected = %d", len(actual), len(c.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			if word != expectedWord {
				t.Errorf("Got word = %s, expected = %s", word, expectedWord)
				continue
			}
			// and fail the test
		}
	}
}
