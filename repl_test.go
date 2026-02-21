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
			input:    "  wa  kA ri mA se  		N  ",
			expected: []string{"wa", "ka", "ri", "ma", "se", "n"},
		},
		{
			input:    "why  was  SIX     afraid of    SEVEN   ?",
			expected: []string{"why", "was", "six", "afraid", "of", "seven", "?"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Inequal Length, Testing Failed")
			return
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected Word and Actual Word do not match, Testing Failed")
			}
		}
	}
	fmt.Println("All Tests Passed!")
}
