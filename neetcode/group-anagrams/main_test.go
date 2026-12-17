package main

import (
	"reflect"
	"sort"
	"testing"
)

func sortResult(res [][]string) {
	for _, group := range res {
		sort.Strings(group)
	}
	sort.Slice(res, func(i, j int) bool {
		if len(res[i]) != len(res[j]) {
			return len(res[i]) < len(res[j])
		}
		return res[i][0] < res[j][0]
	})
}

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected [][]string
	}{
		{
			name:     "empty input",
			input:    []string{},
			expected: [][]string{},
		},
		{
			name:     "single string",
			input:    []string{"a"},
			expected: [][]string{{"a"}},
		},
		{
			name:     "all anagrams",
			input:    []string{"eat", "tea", "ate"},
			expected: [][]string{{"ate", "eat", "tea"}},
		},
		{
			name:     "no anagrams",
			input:    []string{"abc", "def", "ghi"},
			expected: [][]string{{"abc"}, {"def"}, {"ghi"}},
		},
		{
			name:     "mixed anagrams",
			input:    []string{"eat", "tea", "tan", "ate", "nat", "bat"},
			expected: [][]string{{"ate", "eat", "tea"}, {"nat", "tan"}, {"bat"}},
		},
		{
			name:     "empty strings",
			input:    []string{"", ""},
			expected: [][]string{{"", ""}},
		},
		{
			name:     "different lengths",
			input:    []string{"a", "ab", "ba"},
			expected: [][]string{{"a"}, {"ab", "ba"}},
		},
	}

	functions := []struct {
		name string
		fn   func([]string) [][]string
	}{
		{"groupAnagrams", groupAnagrams},
	}

	for _, f := range functions {
		t.Run(f.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					got := f.fn(tt.input)
					
					// Sort both for comparison
					sortResult(got)
					sortResult(tt.expected)

					if !reflect.DeepEqual(got, tt.expected) {
						t.Errorf("groupAnagrams() = %v, want %v", got, tt.expected)
					}
				})
			}
		})
	}
}
