package internal

import "strings"

func SortAtoZ(names []string) {
	for i :=0; i < len(names)-1; i++ {
		for j := 0; j < len(names)-1-i; j++ {
			left := strings.TrimPrefix(names[j], ".")
			right := strings.TrimPrefix(names[j+1], ".")
			
			if strings.ToLower(left) > strings.ToLower(right) {
				names[j],names[j+1] = names[j+1],names[j]
			}
		}
	}
}