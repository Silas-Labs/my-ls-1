package internal

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

// PrintLong prints files in long format (-l), with colors and total calculation.
func PrintLong(path string, files []string) {
	var total int64

	// ---- calculate total ----
	for _, name := range files {

				fullPath := path + "/" + name

		info, err := os.Lstat(fullPath)
		if err != nil {
			continue
		}

		sys, ok := info.Sys().(*syscall.Stat_t)
		if ok {
			total += sys.Blocks
		}
	}

	// print total in 1K blocks
	fmt.Println("total", total/2)

	// ---- print each file ----
	for _, name := range files {

		fullPath := path + "/" + name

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

		// ---- permissions (includes file type) ----
		out.WriteString(strings.ToLower(info.Mode().String()) + " ")

		// ---- links ----
		out.WriteString(strconv.FormatUint(uint64(sys.Nlink), 10) + " ")

		// ---- user and group ----
		usr, err := user.LookupId(strconv.Itoa(int(sys.Uid)))
		username := "unknown"
		if err == nil {
			username = usr.Username
		}
		out.WriteString(username + " ")

		grp, err := user.LookupGroupId(strconv.Itoa(int(sys.Gid)))
		groupname := "unknown"
		if err == nil {
			groupname = grp.Name
		}
		out.WriteString(groupname + " ")

		// ---- size ----
		out.WriteString(strconv.FormatInt(info.Size(), 10) + " ")

		// ---- modification time ----
		out.WriteString(info.ModTime().Format("Jan 2 15:04") + " ")

		displayName := info.Name()

		// ---- symlink support ----
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(fullPath)
			if err == nil {
				displayName = "\033[33m" + displayName + " -> " + target + "\033[0m"
			}
		}

		// ---- optional coloring ----
		if info.IsDir() {
			out.WriteString("\033[34m" + displayName + "\033[0m")
		} else if info.Mode()&os.ModeSymlink == 0 { // avoid overwriting symlink color
			out.WriteString("\033[31m" + displayName + "\033[0m")
		} else {
			out.WriteString(displayName)
		}

		fmt.Println(out.String())
	}
}

func PrintShort(path string, files []string) {
	for _, name := range files {

		// build the correct path for each file
		fullPath := name
		if path != "." {
			fullPath = path + "/" + name
		}

		info, err := os.Lstat(fullPath)
		displayName := name

		if err == nil {
			// ---- symlink coloring ----
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(fullPath)
				if err == nil {
					displayName = "\033[33m" + displayName + " -> " + target + "\033[0m"
				} else {
					displayName = "\033[33m" + displayName + "\033[0m"
				}
			} else if info.IsDir() {
				// ---- directory coloring ----
				displayName = "\033[34m" + displayName + "\033[0m"
			} else {
				// ---- regular file coloring ----
				displayName = "\033[31m" + displayName + "\033[0m"
			}
		}

		fmt.Print(displayName, " ")
	}
	fmt.Println()
}
