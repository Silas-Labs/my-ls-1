package internal

import (
	"os"
	"strings"
)

type Options struct{
	Dirs []string
	All,Long,Reverse,Recursive bool
}

func GetInputs() *Options {
	args := os.Args[1:]
	inputs := &Options{}

	if len(args) == 0 {
		inputs.Dirs = append(inputs.Dirs, ".")
		return inputs
	}

	for _, v := range args {
		// Handle directories
		if strings.Contains(v, "/") || v == "." || v == ".." {
			inputs.Dirs = append(inputs.Dirs, v)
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
