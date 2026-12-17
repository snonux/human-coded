package main

import "fmt"

func main() {
	fmt.Println(twoSum([]int{3, 4, 5, 6}, 7))
	fmt.Println(twoSum([]int{5, 5}, 10))
}

func twoSum(nums []int, target int) []int {
	m := make(map[int]int)

	for i, n := range nums {
		diff := target - n
		if j, found := m[diff]; found {
			return []int{j, i}
		}
		m[n] = i
	}

	return []int{}
}
