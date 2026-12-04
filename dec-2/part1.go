package main

import (
	"fmt"
	"os"
)

func Part1() {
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
	fmt.Println(input)
	ans := calculateDistance(input)
	fmt.Println(ans)

}

func calculateDistance(input string) int {
	orderString := "roygbv"
	var ans int
	var pointer int
	pointer = 0
	ans = 0

	for _, val := range input {
		for {
			pointer = (pointer + 1) % 6
			ans++
			if rune(orderString[pointer]) == val {
				break
			}
		}
	}

	return ans
}
