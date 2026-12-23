package main

import (
	"fmt"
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
			input:    "123 456 789",
			expected: []string{"123", "456", "789"},
		},
		{
			input:    " Muhammad SAAD   MAteen",
			expected: []string{"muhammad", "saad", "mateen"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		fmt.Printf("%q\n", actual)
		fmt.Printf("%q\n", c.expected)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("Expected output length mismatched.")
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("word and expectedWord are mismatched")
			}
		}
	}
}
