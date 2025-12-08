package main

import (
	"bufio"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("2025/day6/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var rows []string
	maxLen := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		rows = append(rows, line)
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	if len(rows) == 0 {
		return
	}

	for i := range rows {
		if len(rows[i]) < maxLen {
			rows[i] = rows[i] + makePadding(maxLen-len(rows[i]))
		}
	}

	opRow := len(rows) - 1
	numRows := len(rows) - 1 // rows with digits

	total := 0
	var stack []int

	for col := maxLen - 1; col >= 0; col-- {
		numStr := ""
		for r := 0; r < numRows; r++ {
			ch := rows[r][col]
			if ch != ' ' {
				numStr += string(ch)
			}
		}
		if numStr != "" {
			val, err := strconv.Atoi(numStr)
			if err != nil {
				panic(err)
			}
			stack = append(stack, val)
		}

		op := rows[opRow][col]
		if op == '+' || op == '*' {
			if len(stack) == 0 {
				panic("operator found without numbers")
			}
			result := stack[0]
			for i := 1; i < len(stack); i++ {
				if op == '+' {
					result += stack[i]
				} else {
					result *= stack[i]
				}
			}
			total += result
			stack = stack[:0]
		}
	}

	println(total)
}

func makePadding(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}
