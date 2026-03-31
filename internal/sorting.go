package internal

import (
	"strings"
	"sort"
)

func SortAtoZ(names []string) {
	sort.SliceStable(names, func(a, b int) bool {
		left := strings.TrimPrefix(names[a], ".")
		right := strings.TrimPrefix(names[b], ".")
		return strings.ToLower(left) < strings.ToLower(right)
	})
}