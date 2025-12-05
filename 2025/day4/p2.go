package main

import (
	"bufio"
	"os"
	"strings"
)

func check(arr [][]string, i, j, aa, bb int) bool {
	if arr[i][j] != "@" {
		return false
	}

	dirs := [][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	count := 0

	for _, d := range dirs {
		ni := i + d[0]
		nj := j + d[1]

		if ni >= 0 && ni < aa && nj >= 0 && nj < bb {
			if arr[ni][nj] == "@" {
				count++
			}
		}
	}

	return count < 4
}
func main() {
	file, err := os.Open("2025/day4/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	ans := 0
	scanner := bufio.NewScanner(file)
	var arr [][]string
	for scanner.Scan() {
		arr = append(arr, strings.Split(scanner.Text(), ""))
	}
	temp := true
	for (temp){
	temp = false
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			if check(arr, i, j, len(arr), len(arr[i])) {
				ans++
				arr[i][j] = "."
				temp = true

			}
		}
	}
}
	println(ans)

}
