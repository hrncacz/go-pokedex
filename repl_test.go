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
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " I have No IdeA what to     test  ",
			expected: []string{"i", "have", "no", "idea", "what", "to", "test"},
		},
		{
			input:    " WhatAboutOneLongString ",
			expected: []string{"whataboutonelongstring"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Length of slice does not match: expected %d vs actual %d", len(c.expected), len(actual))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Expected word does not match actual word: expected %s vs actual %s", expectedWord, word)
			}
		}
	}
}
