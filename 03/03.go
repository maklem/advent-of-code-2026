package main

import (
	"fmt"
	"os"
)

type coordinates struct {
	row int
	col int
}

func main() {
	myfile, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer myfile.Close()

	area := make(map[coordinates]bool)

	buffer := make([]byte, 1)
	row := 0
	col := 0
	col_max := 0
	for {
		_, err := myfile.Read(buffer)
		if err != nil {
			break
		}
		switch buffer[0] {
		case '.':
			area[coordinates{row, col}] = false
			col += 1
		case '#':
			area[coordinates{row, col}] = true
			col += 1
		case '\n':
			col = 0
			row += 1
		}
		col_max = max(col, col_max)
	}

	fmt.Println("Read Area ", row, " x ", col_max)

	squares := 0
	for r := 0; r < row; r++ {
		for c := 0; c < col_max; c++ {
			if area[coordinates{r, c}] {
				max_l := min(col_max-c, row-r)
				for l := 1; l <= max_l; l++ {
					if area[coordinates{r, c + l}] && area[coordinates{r + l, c}] && area[coordinates{r + l, c + l}] {
						squares++
					}
				}
			}
		}
	}

	// Rotated coordinates
	// o: starting point
	// x: original (relative) position (l=4)
	// #: new relative position (l=4, rot=1)
	//
	// .o...x
	// ....#
	// .....
	// #....
	// .x.#.x

	fmt.Println("A: Squares ", squares)

	squares = 0
	for r := 0; r < row; r++ {
		for c := 0; c < col_max; c++ {
			if area[coordinates{r, c}] {
				max_l := row - r
				for l := 1; l <= max_l; l++ {
					min_rot := max(0, l-(col_max-c-1))
					max_rot := min(l, c+1)
					for rot := min_rot; rot < max_rot; rot++ {
						if area[coordinates{r + rot, c + l - rot}] &&
							area[coordinates{r + l - rot, c - rot}] &&
							area[coordinates{r + l, c + l - 2*rot}] {
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Println("B: Squares ", squares)
}
