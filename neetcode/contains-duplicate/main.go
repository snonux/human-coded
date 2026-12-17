package main

import "sort"

func main() {
}

// hasDuplicate1 uses a hash map to track seen numbers.
// Time Complexity: O(n) - we iterate through the slice once.
// Space Complexity: O(n) - in the worst case, we store all elements in the map.
func hasDuplicate1(nums []int) bool {
	hash := make(map[int]int, len(nums))

	for _, num := range nums {
		if _, ok := hash[num]; ok {
			return true
		} else {
			hash[num] = 1
		}
	}

	return false
}

// hasDuplicate2 uses nested loops to compare every pair of elements.
// Time Complexity: O(n^2) - for each element, we scan the entire slice.
// Space Complexity: O(1) - no extra memory is allocated relative to input size.
func hasDuplicate2(nums []int) bool {
	for i, numA := range nums {
		for j, numB := range nums {
			if i != j && numA == numB {
				return true
			}
		}
	}
	return false
}

// hasDuplicate sorts the slice and then checks adjacent elements.
// Time Complexity: O(n log n) - dominated by the sorting algorithm.
// Space Complexity: O(1) or O(log n) - sort.Ints sorts in-place.
func hasDuplicate(nums []int) bool {
	sort.Ints(nums)
	for i := 0; i < len(nums)-1; i++ {
		if nums[i] == nums[i+1] {
			return true
		}
	}
	return false
}
