package main

import (
	"bufio"
	"fmt"
	"os"
)

func getNum(num []int) int {
	lar := -1
	secondLar := -1
	index := -1
	for i := 0; i < len(num)-1; i++ {
		if num[i] > lar {
			lar = num[i]
			index = i
		}
	}
	if index == len(num)-1 {

		return lar*10 + num[len(num)-1]

	}

	for i := index + 1; i < len(num); i++ {
		if num[i] >= secondLar {
			secondLar = num[i]
		}
	}
	return lar*10 + secondLar

}
func main() {
	file, err := os.Open("2025/day3/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	arr := [][]int{}
	for scanner.Scan() {
		runnes := []rune(scanner.Text())
		temp := []int{}
		for _, r := range runnes {
			temp = append(temp, int(r-'0'))
		}
		arr = append(arr, temp)
	}
	ans := 0
	for i := 0; i < len(arr); i++ {
		temp := arr[i]
		fmt.Println(temp)
		aa := getNum(temp)
		println(aa)
		ans += aa

	}
	println(ans)

}
