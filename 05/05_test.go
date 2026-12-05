package main

import (
	"testing"
)

func _test_button(t *testing.T, line string, expect Button) {
	if read_button(line) != expect {
		t.Error("number button failed")
	}
}

func TestReadbutton(t *testing.T) {
	_test_button(t, "[1]", Button{Append, 1, 0})
	_test_button(t, "[*1]", Button{Multiply, 1, 0})
	_test_button(t, "[/1]", Button{Divide, 1, 0})
	_test_button(t, "[oct]", Button{Octal, 0, 0})
}

func _test_operate(t *testing.T, input int, op Button, expect int) {
	output := operate(input, op)
	if output != expect {
		t.Errorf("operation failed failed %d -> %d, expected %d", input, output, expect)
	}
}

func TestOperate(t *testing.T) {
	_test_operate(t, 123, Button{Append, 4, 0}, 1234)
	_test_operate(t, 16, Button{Octal, 0, 0}, 20)
	_test_operate(t, 20, Button{Octal, 0, 0}, 24)
	_test_operate(t, 1234, Button{Replace, 2, 4}, 1434)
	_test_operate(t, 20, Button{Replace, 0, 4}, 24)
	_test_operate(t, 20, Button{Replace, 2, 4}, 40)
	_test_operate(t, 0, Button{Replace, 0, 5}, 5)
}
