package main

import (
	"testing"
)

func TestHasDuplicate(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected bool
	}{
		{
			name:     "Empty slice",
			nums:     []int{},
			expected: false,
		},
		{
			name:     "Single element",
			nums:     []int{1},
			expected: false,
		},
		{
			name:     "No duplicates",
			nums:     []int{1, 2, 3, 4, 5},
			expected: false,
		},
		{
			name:     "Simple duplicate",
			nums:     []int{1, 2, 3, 1},
			expected: true,
		},
		{
			name:     "Duplicates at start",
			nums:     []int{1, 1, 2, 3},
			expected: true,
		},
		{
			name:     "All same elements",
			nums:     []int{7, 7, 7, 7},
			expected: true,
		},
		{
			name:     "Negative numbers no duplicates",
			nums:     []int{-1, -2, -3},
			expected: false,
		},
		{
			name:     "Negative numbers with duplicates",
			nums:     []int{-1, -2, -1},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasDuplicate(tt.nums)
			if got != tt.expected {
				t.Errorf("hasDuplicate(%v) = %v; want %v", tt.nums, got, tt.expected)
			}
		})
	}
}
