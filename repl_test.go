package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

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

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}

	original := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = original }()

	fn()

	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading stdout: %v", err)
	}
	return string(out)
}

func runSubprocess(t *testing.T, testName, stdin string) (string, int) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+testName+"$")
	cmd.Env = append(os.Environ(), "POKEDEX_SUBPROCESS=1")
	cmd.Stdin = strings.NewReader(stdin)

	out, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("subprocess timed out\noutput: %q", out)
	}

	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("running subprocess: %v", err)
	}
	return string(out), exitCode
}

func TestCommandHelp(t *testing.T) {
	config := &Config{
		commands: map[string]Command{
			"catch":   {name: "catch", description: "Catch a Pokemon"},
			"inspect": {name: "inspect", description: "Inspect a Pokemon"},
		},
	}

	var err error
	out := captureStdout(t, func() {
		err = commandHelp(config, "")
	})

	if err != nil {
		t.Fatalf("got error %v, want nil", err)
	}

	expected := []string{
		"Welcome to the Pokedex!",
		"Usage:",
		"\ncatch: Catch a Pokemon\n",
		"\ninspect: Inspect a Pokemon\n",
	}
	for _, want := range expected {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n got: %q", want, out)
		}
	}
}

func TestCommandExit(t *testing.T) {
	if os.Getenv("POKEDEX_SUBPROCESS") == "1" {
		commandExit(&Config{}, "")
		return
	}

	out, exitCode := runSubprocess(t, "TestCommandExit", "")

	if exitCode != 0 {
		t.Errorf("got exit code %d, want 0", exitCode)
	}
	want := "Closing the Pokedex... Goodbye!"
	if !strings.Contains(out, want) {
		t.Errorf("output missing %q\n got: %q", want, out)
	}
}

func TestStartRepl(t *testing.T) {
	if os.Getenv("POKEDEX_SUBPROCESS") == "1" {
		main()
		return
	}

	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "exit command",
			input:    "exit\n",
			expected: []string{"Pokedex > ", "Closing the Pokedex... Goodbye!"},
		},
		{
			name:     "help command",
			input:    "help\nexit\n",
			expected: []string{"Welcome to the Pokedex!", "\nhelp: Displays a help message\n"},
		},
		{
			name:     "unknown command",
			input:    "pikachu\nexit\n",
			expected: []string{"Unknown command"},
		},
		{
			name:     "uppercase and extra spaces",
			input:    "   HELP   \nexit\n",
			expected: []string{"Welcome to the Pokedex!"},
		},
		{
			name:     "only first word is used",
			input:    "help me please\nexit\n",
			expected: []string{"Welcome to the Pokedex!"},
		},
		{
			name:     "empty lines are skipped",
			input:    "\n   \nexit\n",
			expected: []string{"Pokedex > Pokedex > Pokedex > Closing"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, exitCode := runSubprocess(t, "TestStartRepl", c.input)

			if exitCode != 0 {
				t.Errorf("input: %q\ngot exit code %d, want 0", c.input, exitCode)
			}
			for _, want := range c.expected {
				if !strings.Contains(out, want) {
					t.Errorf("input: %q\noutput missing %q\n got: %q", c.input, want, out)
				}
			}
		})
	}
}

func TestStartReplCustomConfig(t *testing.T) {
	if os.Getenv("POKEDEX_SUBPROCESS") == "1" {
		config := &Config{}
		config.commands = map[string]Command{
			"fail": {
				name: "fail",
				callback: func(c *Config, _ string) error {
					return errors.New("something went wrong")
				},
			},
			"check": {
				name: "check",
				callback: func(c *Config, _ string) error {
					if c == config {
						fmt.Println("same config")
					}
					return nil
				},
			},
			"exit": {name: "exit", callback: commandExit},
		}
		startRepl(config)
		return
	}

	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "callback error is printed",
			input:    "fail\nexit\n",
			expected: "Pokedex > something went wrong\n",
		},
		{
			name:     "callback receives the same config",
			input:    "check\nexit\n",
			expected: "Pokedex > same config\n",
		},
		{
			name:     "commands outside config are unknown",
			input:    "help\nexit\n",
			expected: "Pokedex > Unknown command\n",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, exitCode := runSubprocess(t, "TestStartReplCustomConfig", c.input)

			if exitCode != 0 {
				t.Errorf("input: %q\ngot exit code %d, want 0", c.input, exitCode)
			}
			if !strings.Contains(out, c.expected) {
				t.Errorf("input: %q\noutput missing %q\n got: %q", c.input, c.expected, out)
			}
		})
	}
}
