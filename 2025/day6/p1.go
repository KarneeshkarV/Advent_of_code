package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("2025/day6/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var arr [][]string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		temp := strings.Fields(line)
		arr = append(arr, temp)
	}
	n := len(arr)
	m := len(arr[0])
	ans := 0
	for i := 0; i < m; i++ {
		temp := 0
		var arrTemp []int
		sign := 0
		if arr[n-1][i] == "*" {
			sign = 1
		}
		for j := 0; j < n-1; j++ {
			num, err := strconv.Atoi(arr[j][i])
			if err != nil {
				panic(err)
			}
			arrTemp = append(arrTemp, num)

		}
		if sign == 1 {
			temp = arrTemp[0]
			for j := 1; j < len(arrTemp); j++ {
				temp = temp * arrTemp[j]
			}
		} else {
			temp = arrTemp[0]
			for j := 1; j < len(arrTemp); j++ {
				temp = temp + arrTemp[j]
			}
		}
		ans += temp
	}
	println(ans)

}
