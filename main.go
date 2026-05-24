package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type options struct {
	searchArchives bool
	compressedOnly bool
	subdirTotals   bool
	pause          bool
}

func usage(showExtra bool) {
	fmt.Println()
	fmt.Println("Quick File Finder for GO version 10")
	fmt.Println("Copyright 1989-2026 by Bieberlabs; No rights reserved.")
	fmt.Println("Go version developed with ChatGPT")
	fmt.Println("")
	
	fmt.Println("usage:  qf [switches] filespec [switches] [>outfile]")
	fmt.Println()
	fmt.Println("Switches:")
	fmt.Println("    /A  - Search all drives")
	fmt.Println("    /B  - Bare display; no extra file information")
	fmt.Println("    /C  - Start in the current directory and search its branches")
	fmt.Println("    --cf, -cf, /CF - Search compressed files")
	fmt.Println("    --co, -co, /CO - Only display files within a compressed file")
	fmt.Println("    --p,  -p,  /P  - Pause mode")
	fmt.Println("    --t,  -t,  /T  - Print subdirectory totals")

	if showExtra {
		fmt.Println()
		fmt.Println("Compressed file formats currently supported:")
		fmt.Println()
		fmt.Println("    PKARC/PKPAK - PKware, Inc.            PKZIP - PKware, Inc.")
		fmt.Println("    PAK         - Nogate Consulting       DWC   - Dean W. Cooper")
		fmt.Println("    ARC         - SEA, Inc.               ZOO   - Rahul Dhesi")
		fmt.Println("    LARC/LHA/LZH/LZS                      TAR")
		fmt.Println("    CAB                                   ARJ, RAR4 experimental")
		fmt.Println("    7Z listed, not implemented yet - but on the list")
	}
}

func parseArgs(args []string) (string, string, options, bool) {
	opt := options{}
	var parms []string

	for _, arg := range args {
		if arg == "" {
			continue
		}
		if arg == "?" {
			return ".", "", opt, true
		}

		// A leading slash can be a DOS-style switch, but on Unix it can also
		// be a real path.  The root path itself is definitely a filespec.
		if arg == string(os.PathSeparator) {
			parms = append(parms, arg)
			continue
		}

		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			sw := strings.ToUpper(arg[2:])
			sw = strings.TrimPrefix(sw, "-")
			switch sw {
			case "?", "H", "HELP", "E":
				return ".", "", opt, true
			case "CF":
				opt.searchArchives = true
			case "CO":
				opt.compressedOnly = true
				opt.searchArchives = true
			case "T":
				opt.subdirTotals = true
			case "P":
				opt.pause = true
			case "A", "B", "C":
				// Accepted for command-line compatibility.
			default:
				parms = append(parms, arg)
			}
			continue
		}

		if arg[0] == '/' || arg[0] == '-' {
			sw := strings.ToUpper(arg[1:])
			switch sw {
			case "?", "H", "HELP", "E":
				return ".", "", opt, true
			case "CF":
				opt.searchArchives = true
			case "CO":
				opt.compressedOnly = true
				opt.searchArchives = true
			case "T":
				opt.subdirTotals = true
			case "P":
				opt.pause = true
			case "A", "B", "C":
				// Accepted for command-line compatibility.  The current port
				// keeps the parser contract without implementing every action.
			default:
				parms = append(parms, arg)
			}
			continue
		}
		parms = append(parms, arg)
	}

	if len(parms) == 0 {
		return ".", "", opt, true
	}

	// On DOS, wildcards arrive intact.  On Unix shells, a bare * is expanded
	// before QF sees it.  If every non-switch argument is an existing item in
	// the same directory, this is almost certainly that case; restore the QF
	// filespec the user meant.
	if len(parms) > 1 && looksLikeShellExpandedStar(parms) {
		return shellExpandedRoot(parms), "*.*", opt, false
	}

	root, pattern := splitFileSpecPath(parms[0])
	return root, pattern, opt, false
}

func splitFileSpecPath(filespec string) (string, string) {
	filespec = strings.ReplaceAll(filespec, "\\", string(os.PathSeparator))
	dir, file := filepath.Split(filespec)
	if dir == "" {
		dir = "."
	} else {
		dir = filepath.Clean(dir)
	}
	return dir, splitFileSpec(file)
}

func shellExpandedRoot(args []string) string {
	if len(args) == 0 {
		return "."
	}
	firstDir := filepath.Clean(filepath.Dir(args[0]))
	for _, arg := range args[1:] {
		if filepath.Clean(filepath.Dir(arg)) != firstDir {
			return "."
		}
	}
	return firstDir
}

func looksLikeShellExpandedStar(args []string) bool {
	for _, arg := range args {
		if strings.ContainsAny(arg, "*?") {
			return false
		}
		if _, err := os.Stat(arg); err != nil {
			return false
		}
	}
	return true
}

func main() {
	envArgs := strings.Fields(os.Getenv("QF_OPT"))
	allArgs := append(envArgs, os.Args[1:]...)

	root, pattern, opt, showUsage := parseArgs(allArgs)
	if showUsage {
		usage(true)
		return
	}

	fs := NewFileSystemArchive(root, opt.searchArchives, opt.compressedOnly)
	result := fs.Search(pattern)
	if result == nil {
		fmt.Println()
		fmt.Printf(" %11s file(s) found.\n", longToString(0, 0))
		return
	}

	PrintSearchResult(result, opt)
}
