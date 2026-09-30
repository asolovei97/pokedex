package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "extra spaces around and between words",
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "leading spaces and mixed case",
			input:    "                  Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			name:     "single word",
			input:    "smth",
			expected: []string{"smth"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "only spaces",
			input:    "     ",
			expected: []string{},
		},
		{
			name:     "tabs and newlines",
			input:    "\tSquirtle\n  Eevee\n",
			expected: []string{"squirtle", "eevee"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := cleanInput(c.input)

			if len(actual) != len(c.expected) {
				t.Fatalf("input: %q\n got: %q (len %d)\nwant: %q (len %d)",
					c.input, actual, len(actual), c.expected, len(c.expected))
			}

			for i := range actual {
				if actual[i] != c.expected[i] {
					t.Errorf("input: %q\nword %d: got %q, want %q\n got: %q\nwant: %q",
						c.input, i, actual[i], c.expected[i], actual, c.expected)
				}
			}
		})
	}
}
