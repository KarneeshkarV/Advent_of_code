package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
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

		if strings.HasPrefix(text, "R") {
			pos += num
		} else { // It is "L"
			pos -= num
		}

		pos = pos % 100

		if pos < 0 {
			pos += 100
		}

		if pos == 0 {
			answer++
		}
	}
	println(answer)
}
