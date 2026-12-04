package main

import (
	"fmt"
	"os"
	"strings"
)

func Part2() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// take inputs
	var input string
	for {
		_, err := fmt.Fscan(file, &input)
		if err != nil {
			break
		}
	}
	sortedInput := countSortInput(input)
	ans := calculateDistance(sortedInput)
	fmt.Println(ans)

}

func countSortInput(input string) string {
	countMap := make(map[rune]int)
	for _, val := range input {
		countMap[val]++
	}

	const order = "rvbgyo"
	var sb strings.Builder

	for _, val := range order {
		sb.WriteString(strings.Repeat(string(val), countMap[val]))
	}
	fmt.Println(sb.String())
	return sb.String()
}
