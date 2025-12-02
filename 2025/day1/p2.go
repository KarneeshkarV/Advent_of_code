package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("2025/day1/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	pos := 50
	answer := 0

	for scanner.Scan() {
		text := scanner.Text()
		if text == "" {
			continue
		}

		num, err := strconv.Atoi(text[1:])
		if err != nil {
			panic(err)
		}

		direction := text[0]

		for i := 0; i < num; i++ {
			if direction == 'R' {
				pos++
				if pos == 100 {
					pos = 0
				}
			} else {
				pos--
				if pos < 0 {
					pos = 99
				}
			}

			if pos == 0 {
				answer++
			}
		}
	}

	fmt.Println(answer)
}

