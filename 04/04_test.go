package main

import (
	"testing"
)

func TestTokenizeString(t *testing.T) {
	input := "rg?"
	output := tokenize_string(input)
	expect := []Token{Red, Gre, Any}

	if len(output) != len(expect) {
		t.Errorf("length differs %d != %d", len(output), len(expect))
	} else {
		for i := range output {
			if output[i] != expect[i] {
				t.Errorf("Token differs at index %d: %c != %c", i, output[i], expect[i])
			}
		}
	}
}

func _test_command(t *testing.T, input string, expected int) {
	cmd := command(tokenize_string(input))
	if len(cmd) != expected {
		t.Errorf("Length of command mismatches expectation: %d != %d !", len(cmd), expected)
	}
}
func TestCommand(t *testing.T) {
	_test_command(t, "?rv", 2)
	_test_command(t, "??b?????", 1)
	_test_command(t, "??", 1)
	_test_command(t, "rgbrgbrgbr", 3)
}
