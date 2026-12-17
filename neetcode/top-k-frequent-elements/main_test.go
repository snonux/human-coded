package main

import (
	"reflect"
	"sort"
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
			
			// Since the order of elements with same frequency can vary, 
			// and LeetCode usually doesn't care about order of the result slice,
			// we sort both and compare if they are the same.
			// However, for the "basic case" the current implementation is deterministic 
			// based on SortFunc and map iteration (though map iteration is random in Go).
			
			if len(got) != len(tt.want) {
				t.Errorf("topKFrequent() got length %d, want %d", len(got), len(tt.want))
				return
			}

			// Create copies to sort so we don't mutate the original results if needed
			gotSorted := make([]int, len(got))
			copy(gotSorted, got)
			sort.Ints(gotSorted)

			wantSorted := make([]int, len(tt.want))
			copy(wantSorted, tt.want)
			sort.Ints(wantSorted)

			if !reflect.DeepEqual(gotSorted, wantSorted) {
				t.Errorf("topKFrequent() = %v, want %v (sorted: got %v, want %v)", got, tt.want, gotSorted, wantSorted)
			}
		})
	}
}
