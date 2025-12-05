package main

import (
	"bufio"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("2025/day5/ainput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	//ans := 0
	scanner := bufio.NewScanner(file)
	var arr1 []string
	var arr2 []string
	temp := true
	for scanner.Scan() {
		if scanner.Text() == "" {
			temp = false
		} else {
			if temp {
				arr1 = append(arr1, scanner.Text())
			} else {

				arr2 = append(arr2, scanner.Text())
			}
		}
	}

	type interval struct{ lo, hi int }
	var ranges []interval
	for i := 0; i < len(arr1); i++ {
		parts := strings.Split(arr1[i], "-")
		lo, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		hi, err := strconv.Atoi(parts[1])
		if err != nil {
			panic(err)
		}
		ranges = append(ranges, interval{lo: lo, hi: hi})
	}

	slices.SortFunc(ranges, func(a, b interval) int { return a.lo - b.lo })
	merged := ranges[:0]
	for _, r := range ranges {
		if len(merged) == 0 || r.lo > merged[len(merged)-1].hi+1 {
			merged = append(merged, r)
		} else if r.hi > merged[len(merged)-1].hi {
			merged[len(merged)-1].hi = r.hi
		}
	}

	totalPossible := 0
	for _, r := range merged {
		totalPossible += r.hi - r.lo + 1
	}

	contains := func(x int) bool {
		i := sort.Search(len(merged), func(i int) bool { return merged[i].lo > x })
		if i == 0 {
			return false
		}
		m := merged[i-1]
		return x >= m.lo && x <= m.hi
	}

	ans := 0
	for j := 0; j < len(arr2); j++ {
		num, err := strconv.Atoi(arr2[j])
		if err != nil {
			panic(err)
		}
		if contains(num) {
			ans++
		}

	}

	println(ans)
	println(totalPossible)
}
