package main

import (
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{
			name: "basic case",
			nums: []int{1, 1, 1, 2, 2, 3},
			k:    2,
			want: []int{1, 2},
		},
		{
			name: "single element",
			nums: []int{1},
			k:    1,
			want: []int{1},
		},
		{
			name: "k equals unique elements",
			nums: []int{1, 2},
			k:    2,
			want: []int{1, 2},
		},
		{
			name: "all same frequency",
			nums: []int{1, 2, 3},
			k:    2,
			want: []int{1, 2}, // Any two would be valid, but let's see
		},
		{
			name: "negative numbers",
			nums: []int{-1, -1, -2, 2, 2, 2},
			k:    2,
			want: []int{2, -1},
		},
		{
			name: "multiple with same frequency",
			nums: []int{1, 1, 2, 2, 3, 3},
			k:    2,
			want: []int{1, 2}, // Again, any two
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := topKFrequent(tt.nums, tt.k)

			if len(got) != len(tt.want) {
				t.Errorf("topKFrequent() got length %d, want %d", len(got), len(tt.want))
				return
			}

			// Calculate frequencies of all numbers in input
			counts := make(map[int]int)
			for _, n := range tt.nums {
				counts[n]++
			}

			// Check that every element in 'got' is actually among the top K
			// A simple way: check if any element in 'got' has a lower frequency 
			// than any element NOT in 'got'.
			inGot := make(map[int]bool)
			for _, n := range got {
				inGot[n] = true
			}

			for n, freqGot := range counts {
				if !inGot[n] {
					// n is not in result. It should have frequency <= any element in result.
					for _, g := range got {
						if counts[g] < freqGot {
							t.Errorf("topKFrequent() = %v; element %d (freq %d) is not in result, but element %d (freq %d) is", got, n, freqGot, g, counts[g])
							return
						}
					}
				}
			}
		})
	}
}
