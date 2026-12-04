package main

import (
	"bufio"
	"fmt"
	"os"
)

type Token int

const (
	Red     Token = 1
	Ora     Token = 2
	Yel     Token = 3
	Gre     Token = 4
	Blu     Token = 5
	Vio     Token = 6
	Any     Token = 10
	Invalid Token = 11
)

func tokenize(input rune) Token {
	switch input {
	case 'r':
		return Red
	case 'o':
		return Ora
	case 'y':
		return Yel
	case 'g':
		return Gre
	case 'b':
		return Blu
	case 'v':
		return Vio
	case '?':
		return Any
	}
	return Invalid
}

func tokenize_string(input string) []Token {
	tokenized := make([]Token, 0)
	for _, symbol := range input {
		token := tokenize(symbol)
		if token != Invalid {
			tokenized = append(tokenized, token)
		}
	}
	return tokenized
}

func command(sequence []Token) []Token {
	cmd := make([]Token, 0)
	solving := true
	for solving {
		for i := range cmd {
			cmd[i] = Any
		}
		cmd = append(cmd, Any)

		good_cmd := true
		for i := range sequence {
			if sequence[i] == Any {
				continue
			}
			looppos := i % len(cmd)
			if sequence[i] == cmd[looppos] {
				continue
			}
			if cmd[looppos] == Any {
				cmd[looppos] = sequence[i]
				continue
			}
			good_cmd = false
			break
		}

		if good_cmd {
			break
		}
	}
	return cmd
}

func main() {
	myfile, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer myfile.Close()

	command_count := 0
	file_token := make([]Token, 0)

	scanner := bufio.NewScanner(myfile) //scan the contents of a file and print line by line
	for scanner.Scan() {
		line := scanner.Text()
		line_token := tokenize_string(line)
		cmd := command(line_token)
		command_count += len(cmd)

		file_token = append(file_token, line_token[:]...)
	}

	fmt.Println("A: Commands ", command_count)

	cmd := command(file_token)
	fmt.Println("B: Commands ", len(cmd))
}
