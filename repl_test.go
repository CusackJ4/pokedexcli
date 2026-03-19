package main

import "testing"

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
			input:    "Today is a day that will live in strawberry",
			expected: []string{"today", "is", "a", "day", "that", "will", "live", "in", "strawberry"},
		},
		{
			input:    "Pretty Hate Machine",
			expected: []string{"pretty", "hate", "machine"},
		},
		{
			input:    "Today, we met 0 people named Greg",
			expected: []string{"today,", "we", "met", "0", "people", "named", "greg"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input) // a string entered to clean input
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(c.Input) = %v; expected: %v", actual, c.expected)
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("actual word = %v, expected word = %v", word, expectedWord)
			}

		}
	}

}
