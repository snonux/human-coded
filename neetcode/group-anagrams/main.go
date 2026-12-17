package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
}

func groupAnagrams1(strs []string) (ret [][]string) {
	sortString := func(s string) string {
		r := []rune(s)

		sort.Slice(r, func(i, j int) bool {
			return r[i] < r[j]
		})

		return string(r)
	}

	groupMap := make(map[string][]string)

	for _, str := range strs {
		sorted := sortString(str)
		group := groupMap[sorted]
		group = append(group, str)
		groupMap[sorted] = group
	}

	for _, v := range groupMap {
		ret = append(ret, v)
	}

	return ret
}

func groupAnagrams2(strs []string) (ret [][]string) {
	freqKey := func(s string) string {
		var inds [26]int
		for _, c := range s {
			ind := int(c) - 97
			inds[ind]++
		}
		var sb strings.Builder
		for _, v := range inds {
			sb.WriteString(fmt.Sprintf("%d.", v))
		}
		return sb.String()
	}

	m := make(map[string][]string)
	for _, str := range strs {
		key := freqKey(str)
		group := m[key]
		m[key] = append(group, str)
	}

	for _, group := range m {
		ret = append(ret, group)
	}

	return ret
}

func groupAnagrams(strs []string) (ret [][]string) {
	ret = [][]string{}
	groups := make(map[[26]int][]string)

	for _, s := range strs {
		var freqs [26]int
		for i := 0; i < len(s); i++ {
			freqs[s[i]-'a']++
		}
		groups[freqs] = append(groups[freqs], s)
	}

	for _, group := range groups {
		ret = append(ret, group)
	}

	return
}
