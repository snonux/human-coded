package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	fmt.Println(topKFrequent([]int{1, 2, 2, 3, 3, 3}, 2))
}

// First solution: Bruteforce
func topKFrequent(nums []int, k int) (ret []int) {
	m := make(map[int]int)
	for _, n := range nums {
		m[n]++
	}

	type pair struct{ num, freq int }
	var freqs []pair

	for num, freq := range m {
		freqs = append(freqs, pair{num, freq})
	}

	slices.SortFunc(freqs, func(a, b pair) int {
		return cmp.Compare(b.freq, a.freq)
	})

	for i := 0; i < k; i++ {
		ret = append(ret, freqs[i].num)
	}

	return ret
}

// Second solution: Use a binary search tree which can be rebalanced
