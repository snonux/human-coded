package main

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{
			name:   "basic case",
			nums:   []int{2, 7, 11, 15},
			target: 9,
			want:   []int{0, 1},
		},
		{
			name:   "non-adjacent elements",
			nums:   []int{3, 2, 4},
			target: 6,
			want:   []int{1, 2},
		},
		{
			name:   "same values",
			nums:   []int{3, 3},
			target: 6,
			want:   []int{0, 1},
		},
		{
			name:   "no solution",
			nums:   []int{1, 2, 3},
			target: 7,
			want:   []int{},
		},
		{
			name:   "should not use same element twice",
			nums:   []int{3, 2, 4},
			target: 6,
			want:   []int{1, 2},
		},
		{
			name:   "negative numbers",
			nums:   []int{-1, -2, -3, -4, -5},
			target: -8,
			want:   []int{2, 4},
		},
		{
			name:   "mixed positive and negative",
			nums:   []int{-1, 2, 3, -4, 5},
			target: 1,
			want:   []int{0, 1},
		},
		{
			name:   "target zero",
			nums:   []int{0, 4, 3, 0},
			target: 0,
			want:   []int{0, 3},
		},
		{
			name:   "minimum size input",
			nums:   []int{1, 2},
			target: 3,
			want:   []int{0, 1},
		},
		{
			name:   "minimum size input no solution",
			nums:   []int{1, 2},
			target: 4,
			want:   []int{},
		},
		{
			name:   "all same numbers target possible",
			nums:   []int{2, 2, 2, 2},
			target: 4,
			want:   []int{0, 1},
		},
		{
			name:   "all same numbers target impossible",
			nums:   []int{2, 2, 2, 2},
			target: 5,
			want:   []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := twoSum(tt.nums, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("twoSum() = %v, want %v", got, tt.want)
			}
		})
	}
}
