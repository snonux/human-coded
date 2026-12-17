package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println(isAnagram("racecar", "carrace"))
}

// isAnagram1 uses two maps to track character frequencies.
// Time Complexity: O(n) - we traverse each string and then compare the maps.
// Space Complexity: O(n) - worst case, we store all characters in maps.
func isAnagram1(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sMap := make(map[rune]int, len(s))
	tMap := make(map[rune]int, len(s))

	fill := func(m map[rune]int, str string) {
		for _, char := range str {
			m[char]++
		}
	}

	same := func(m1, m2 map[rune]int) bool {
		if len(m1) != len(m2) {
			return false
		}
		for k, v := range m1 {
			if m2[k] != v {
				return false
			}
		}
		return true
	}

	fill(sMap, s)
	fill(tMap, t)

	return same(sMap, tMap)
}

// isAnagram2 sorts both strings and compares the results.
// Time Complexity: O(n log n) - dominated by sorting.
// Space Complexity: O(n) - to store the rune slices for sorting.
func isAnagram2(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	a := []rune(s)
	b := []rune(t)

	slices.Sort(a)
	slices.Sort(b)

	return slices.Equal(a, b)
}

// isAnagram3 uses two fixed-size arrays for ASCII characters.
// Time Complexity: O(n) - linear scan of strings plus a constant-time array check.
// Space Complexity: O(1) - uses two arrays of fixed size 256.
func isAnagram3(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var auxA, auxB [256]uint8

	for i, a := range s {
		b := t[i]
		auxA[a]++
		auxB[b]++
	}

	for i, a := range auxA {
		if a != auxB[i] {
			return false
		}
	}

	return true
}

// isAnagram uses a single fixed-size array for ASCII characters with early exit.
// Time Complexity: O(n) - linear scan of strings.
// Space Complexity: O(1) - uses one array of fixed size 256.
func isAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var aux [256]int

	for i := range s {
		aux[s[i]]++
	}

	for i := range t {
		char := t[i]
		aux[char]--

		if aux[char] < 0 {
			return false
		}
	}

	return true
}
