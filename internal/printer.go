package internal

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// PrintLong prints files in long format (-l).
// showTotal determines if the "total X" block count line is printed.
func PrintLong(path string, files []string, showTotal bool) {
	var total int64

	// ---- calculate total ----
	if showTotal {
		for _, name := range files {
			fullPath := JoinPaths(path, name)
			info, err := os.Lstat(fullPath)
			if err != nil {
				continue
			}

			sys, ok := info.Sys().(*syscall.Stat_t)
			if ok {
				total += sys.Blocks
			}
		}
		// print total in 1K blocks (sys.Blocks is usually 512-byte blocks)
		fmt.Println("total", total/2)
	}

	// ---- print each file ----
	for _, name := range files {
		fullPath := JoinPaths(path, name)
		info, err := os.Lstat(fullPath)
		if err != nil {
			fmt.Println(err)
			continue
		}

		sys, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}

		var out strings.Builder

		// ---- permissions ----
		out.WriteString(strings.ToLower(info.Mode().String()) + " ")

		// ---- links ----
		out.WriteString(strconv.FormatUint(uint64(sys.Nlink), 10) + " ")

		// ---- user and group ----
		usr, _ := user.LookupId(strconv.Itoa(int(sys.Uid)))
		grp, _ := user.LookupGroupId(strconv.Itoa(int(sys.Gid)))
		out.WriteString(usr.Username + " " + grp.Name + " ")

		// ---- size ----
		out.WriteString(fmt.Sprintf("%8d ", info.Size()))

		// ---- modification time ----
		modTime := info.ModTime()
		now := time.Now()
		sixMonthsAgo := now.AddDate(0, -6, 0)

		// If the file is older than 6 months or in the future, show the year
		if modTime.Before(sixMonthsAgo) || modTime.After(now) {
			out.WriteString(modTime.Format("Jan _2  2006") + " ")
		} else {
			out.WriteString(modTime.Format("Jan _2 15:04") + " ")
		}

		displayName := name

		// ---- symlink support ----
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(fullPath)
			if err == nil {
				displayName = "\033[33m" + displayName + " -> " + target + "\033[0m"
			}
		}

		// ---- coloring ----
		if info.IsDir() {
			// Blue for Directories
			out.WriteString("\033[34m" + displayName + "\033[0m")
		} else if info.Mode()&os.ModeSymlink != 0 {
			// Cyan or Yellow for Symlinks
			out.WriteString("\033[36m" + displayName + "\033[0m")
		} else if info.Mode()&0111 != 0 {
			// Green for Executables (checks if any 'x' bit is set)
			out.WriteString("\033[32m" + displayName + "\033[0m")
		} else {
			// Red (or default) for Regular Files
			out.WriteString( displayName )
		}

		fmt.Println(out.String())
	}
}

func PrintShort(path string, files []string) {
	for _, name := range files {
		fullPath := JoinPaths(path, name)
		info, err := os.Lstat(fullPath)
		displayName := name

		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				displayName = "\033[33m" + name + "\033[0m"
			} else if info.IsDir() {
				displayName = "\033[34m" + name + "\033[0m"
			} else {
				displayName = "\033[31m" + name + "\033[0m"
			}
		}
		fmt.Printf("%s  ", displayName)
	}
	fmt.Println()
}
