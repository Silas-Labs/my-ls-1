package internal

import (
	"os"
	"strings"
)

type Options struct{
	dirs []string
	All,Long,Reverse,Recursive bool
}

func GetPath() *Options {
	args := os.Args[1:]
	inputs := &Options{}

	if len(args) == 0 {
		inputs.dirs = append(inputs.dirs, ".")
		return inputs
	}

	for _, v := range args {
		// Handle directories
		if strings.Contains(v, "/") || v == "." || v == ".." {
			inputs.dirs = append(inputs.dirs, v)
			continue
		}

		// Handle flags like -alrR
		if strings.HasPrefix(v, "-") {
			for _, ch := range v[1:] {
				switch ch {
				case 'a':
					inputs.All = true
				case 'l':
					inputs.Long = true
				case 'r':
					inputs.Reverse = true
				case 'R':
					inputs.Recursive = true
				}
			}
		}
	}

	return inputs
}
