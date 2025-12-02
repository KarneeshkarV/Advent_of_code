package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func check(num int) bool {
	s := strconv.Itoa(num)
	n := len(s)

	for length := 1; length <= n/2; length++ {
		if n%length == 0 {
			pattern := s[:length]
			repeats := n / length
			if strings.Repeat(pattern, repeats) == s {
				return true
			}
		}
	}
	return false
}
func main() {
	file, err := os.Open("2025/day2/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	ans := 0
	var lines string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = lines + scanner.Text()
	}
	arr := strings.Split(lines, ",")
	for _, line := range arr {
		temp := strings.Split(line, "-")
		if len(temp) != 2 {
			panic("Invalid input")
		}
		start, err := strconv.Atoi(temp[0])
		if err != nil {
			panic(err)
		}
		end, err := strconv.Atoi(temp[1])
		if err != nil {
			panic(err)
		}
		for i := start; i <= end; i++ {
			if check(i) {
				ans += i
			}

		}
	}
	println(ans)

}
