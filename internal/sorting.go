package internal

import (
	"strings"
	"sort"
)

func SortAtoZ(names []string) {
	sort.SliceStable(names, func(a, b int) bool {
		return strings.ToLower(names[a]) < strings.ToLower(names[b])
	})
}