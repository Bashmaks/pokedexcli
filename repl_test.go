package main

import (
	"testing"
	"fmt"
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
			// add more cases here
		}
	for _, c := range cases {
		actual := cleanInput(c.input)
		fmt.Printf("Input string: %s\n", c.input)
		fmt.Printf("actual = %v\n", actual)
		for _,word := range actual {
			fmt.Println(word)
		}
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("actual length %d does not match the expected length %d", len(actual), len(c.expected))
			return
		}
		for i,word := range actual {
			// word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("%dth word does not match the expected one", i)
				return
			}
		}
	}
}
