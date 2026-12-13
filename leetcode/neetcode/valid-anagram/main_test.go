package main

import (
	"testing"
)

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		t        string
		expected bool
	}{
		{
			name:     "True Anagrams",
			s:        "anagram",
			t:        "nagaram",
			expected: true,
		},
		{
			name:     "Not Anagrams - Different letters",
			s:        "rat",
			t:        "car",
			expected: false,
		},
		{
			name:     "Not Anagrams - Different lengths",
			s:        "a",
			t:        "ab",
			expected: false,
		},
		{
			name:     "Empty strings",
			s:        "",
			t:        "",
			expected: true,
		},
		{
			name:     "Same characters but different counts",
			s:        "aabbc",
			t:        "abbcc",
			expected: false,
		},
		{
			name:     "Case sensitivity",
			s:        "Anagram",
			t:        "nagaram",
			expected: false, // 'A' != 'a'
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAnagram(tt.s, tt.t)
			if got != tt.expected {
				t.Errorf("isAnagram(%q, %q) = %v; want %v", tt.s, tt.t, got, tt.expected)
			}
		})
	}
}

func benchmarkAnagram(b *testing.B, f func(string, string) bool) {
	s := "anagramsarecool"
	t := "coolareanagrams"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(s, t)
	}
}

func BenchmarkIsAnagram1(b *testing.B) { benchmarkAnagram(b, isAnagram1) }
func BenchmarkIsAnagram2(b *testing.B) { benchmarkAnagram(b, isAnagram2) }
func BenchmarkIsAnagram3(b *testing.B) { benchmarkAnagram(b, isAnagram3) }
func BenchmarkIsAnagram(b *testing.B)  { benchmarkAnagram(b, isAnagram) }
