package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

func Part2() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// take inputs
	var numbers []int
	var num int
	for {
		_, err := fmt.Fscan(file, &num)
		if err != nil {
			break
		}
		numbers = append(numbers, num)
	}

	// make a map with counts of the numbers
	counts := make(map[int]int)
	for _, num := range numbers {
		counts[num]++
	}
	//sort keys of the map
	keys := make([]int, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(counts[a], counts[b]),
		)
	})
	// multilply top 3 and return
	top3 := keys[:3]
	ans := top3[0] * top3[1] * top3[2]
	fmt.Println(ans)

}
