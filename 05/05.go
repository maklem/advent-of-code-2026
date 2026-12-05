package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Operation int

const (
	Append   Operation = 1
	Multiply Operation = 2
	Divide   Operation = 3
	Replace  Operation = 4
	Octal    Operation = 5
	Remove   Operation = 6
)

type Button struct {
	op   Operation
	num  int
	num2 int
}

func read_button(line string) Button {
	len := len(line)
	if len < 3 || line[0] != '[' || line[len-1] != ']' {
		panic("string is not a button")
	}
	if len == 3 {
		num, err := strconv.Atoi(line[1:2])
		if err != nil {
			panic(fmt.Sprintf("could not read number in '%s'", line))
		}
		return Button{Append, num, 0}
	}
	if len == 4 {
		num, err := strconv.Atoi(line[2:3])
		if err != nil {
			panic(fmt.Sprintf("could not read number in '%s'", line))
		}
		switch line[1] {
		case '*':
			return Button{Multiply, num, 0}
		case '/':
			return Button{Divide, num, 0}
		}
		panic(fmt.Sprintf("not a valid operation: '%s'", line))
	}
	if len == 5 {
		if line == "[oct]" {
			return Button{Octal, 0, 0}
		}
		panic(fmt.Sprintf("not a valid operation: '%s'", line))
	}
	if len == 6 {
		if line == "[bksp]" {
			return Button{Remove, 0, 0}
		}
		if line[2:4] == "->" {
			num1, err := strconv.Atoi(line[1:2])
			if err != nil {
				panic("")
			}
			num2, err := strconv.Atoi(line[4:5])
			if err != nil {
				panic("")
			}

			return Button{Replace, num1, num2}
		}
		panic(fmt.Sprintf("not a valid operation: '%s'", line))
	}
	panic(fmt.Sprintf("not a valid operation: '%s'", line))
}

func operate(current int, button Button) int {
	if button.op == Append {
		return current*10 + button.num
	}
	if button.op == Multiply {
		return current * button.num
	}
	if button.op == Divide {
		return current / button.num
	}
	if button.op == Remove {
		return current / 10
	}
	if button.op == Replace {
		digits := make([]int, 0)
		for current > 0 {
			digits = append(digits, current%10)
			current /= 10
		}
		if len(digits) == 0 {
			digits = append(digits, 0)
		}
		for i := range digits {
			this := digits[len(digits)-1-i]
			if this == button.num {
				this = button.num2
			}
			current = current*10 + this
		}
		return current
	}
	if button.op == Octal {
		reverse_octal := make([]int, 0)
		for current > 0 {
			reverse_octal = append(reverse_octal, current%8)
			current /= 8
		}
		for i := range reverse_octal {
			current = current*10 + reverse_octal[len(reverse_octal)-1-i]
		}
		return current
	}
	panic("No operation button")
}

func main() {
	myfile, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer myfile.Close()

	buttons := make([]Button, 0)
	scanner := bufio.NewScanner(myfile) //scan the contents of a file and print line by line
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		line := scanner.Text()
		buttons = append(buttons, read_button(line))
	}
	fmt.Println("Buttons: ", len(buttons))

	results := make(map[int]int)

	for _, btn1 := range buttons {
		num1 := operate(0, btn1)
		for _, btn2 := range buttons {
			num2 := operate(num1, btn2)
			for _, btn3 := range buttons {
				num3 := operate(num2, btn3)

				results[num3] += 1
			}
		}
	}
	fmt.Println("Distinct Results: ", len(results))

	sum := 0
	for key := range results {
		sum += key
	}
	fmt.Println("A Sum: ", sum)

	stack := make([]int, 1)
	results_b := make(map[int]int)
	results_b[0] = 1

	for len(stack) > 0 {
		// pop stack
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, btn := range buttons {
			new := operate(current, btn)
			if new >= 10000 {
				continue
			}

			_, exists := results_b[new]
			if !exists {
				stack = append(stack, new)
				results_b[new] = 1
			}
		}
	}

	sum = 0
	for key := range results_b {
		sum += key
	}
	fmt.Println("B Sum: ", sum)

}
