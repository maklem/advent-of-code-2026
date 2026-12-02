package main

import (
	"fmt"
	"os"
)

func index(letter byte) (int, error) {
	switch letter {
	case 'r': // red
		return 0, nil
	case 'o': // orange
		return 1, nil
	case 'y': // yellow
		return 2, nil
	case 'g': // green
		return 3, nil
	case 'b': // blue
		return 4, nil
	case 'v': // violet
		return 5, nil
	}
	return 0, fmt.Errorf("Invalid Character, %c", letter)
}

func step(start byte, to byte) (int, error) {
	s, err := index(start)
	if err != nil {
		return 0, err
	}

	t, err := index(to)
	if err != nil {
		return 0, err
	}

	diff := t - s
	if diff < 1 {
		diff += 6
	}
	return diff, nil
}

func main() {
	myfile, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer myfile.Close()

	buffer := make([]byte, 1)

	current := byte('r')
	travelled := 0

	count := 0
	for {
		_, err := myfile.Read(buffer)
		if err != nil {
			break
		}

		traveller, err := step(current, buffer[0])

		if err == nil {
			travelled += traveller
			current = buffer[0]
			count += 1
		}
	}

	fmt.Println("Result 02-A: ", travelled)

	fmt.Println("Result 02-B: ", count*6-5)
}
