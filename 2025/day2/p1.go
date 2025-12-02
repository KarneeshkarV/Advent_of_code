package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func check(num int) bool {
	temp := strconv.Itoa(num)
	lens := len(temp)
	if temp[0:lens/2] == temp[lens/2:] {
		return true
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
