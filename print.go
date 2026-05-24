package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var months = [...]string{"   ", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

type printTotals struct {
	files uint64
	dirs  uint64
	bytes uint64
}

func PrintSearchResult(result *SearchResult, opt options) {
	if result == nil {
		return
	}

	nameWidth := displayNameWidth(result)
	lastDir := ""
	totals := printTotals{}

	for _, group := range result.Groups {
		if isArchivePath(group.Container) {
			dir := filepath.Dir(group.Container)
			if dir != lastDir {
				fmt.Printf("\n%s\n", dir)
				lastDir = dir
			}
			showArchiveHeader(group.Container, nameWidth)
		} else {
			if group.Container != lastDir {
				fmt.Printf("\n%s\n", group.Container)
				lastDir = group.Container
			}
		}

		groupTotals := printTotals{}
		for _, e := range group.Entries {
			ShowFileInfo(&e, nameWidth)
			addTotals(&groupTotals, &e)
			addTotals(&totals, &e)
		}

		if opt.subdirTotals && (groupTotals.files != 0 || groupTotals.dirs != 0) {
			showSubTotal(groupTotals, nameWidth)
		}
	}

	if opt.subdirTotals && (totals.files != 0 || totals.dirs != 0) {
		fmt.Println()
		fmt.Printf("   %s -----------\n", strings.Repeat("=", nameWidth))
		fmt.Printf("   %*s %11s total files/bytes in all directories\n",
			nameWidth, longToString(totals.files+totals.dirs, 0), longToString(totals.bytes, 0))
	}

	fmt.Println()
	if totals.dirs != 0 {
		fmt.Printf(" %11s directory(s) found.\n", longToString(totals.dirs, 0))
	}
	fmt.Printf(" %11s file(s) found.\n", longToString(totals.files, 0))
}

func displayNameWidth(result *SearchResult) int {
	width := 16
	for _, group := range result.Groups {
		if isArchivePath(group.Container) {
			if n := len(strings.ToUpper(filepath.Base(group.Container))); n > width {
				width = n
			}
		}
		for _, e := range group.Entries {
			if n := len(displayName(&e)); n > width {
				width = n
			}
		}
	}
	return width
}

func displayName(pfs *FileStuff) string {
	if pfs == nil {
		return ""
	}
	if pfs.Type&fsMainArchive != 0 {
		return strings.ToUpper(pfs.ArchiveName)
	}
	if pfs.Type&fsArchive != 0 {
		return "*" + strings.ToLower(pfs.Name)
	}
	return strings.ToLower(pfs.Name)
}

func addTotals(t *printTotals, pfs *FileStuff) {
	if pfs == nil {
		return
	}
	if pfs.Type&fsMainArchive != 0 {
		return
	}
	if pfs.Type&fsDirectory != 0 {
		t.dirs++
		return
	}
	t.files++
	t.bytes += uint64(pfs.Size)
}

func showSubTotal(t printTotals, nameWidth int) {
	fmt.Printf("   %s -----------\n", strings.Repeat("-", nameWidth))
	fmt.Printf("   %*s %11s total bytes\n", nameWidth, longToString(t.files+t.dirs, 0), longToString(t.bytes, 0))
}

func showArchiveHeader(path string, nameWidth int) {
	info, err := os.Stat(path)
	fs := FileStuff{Name: filepath.Base(path), ArchiveName: filepath.Base(path), Type: fsMainArchive}
	if err == nil {
		fs.Size = uint32(info.Size())
		fs.Date, fs.Time = dosDateTime(info.ModTime())
		fs.When = info.ModTime()
	}
	ShowFileInfo(&fs, nameWidth)
}

func ShowFileInfo(pfs *FileStuff, nameWidth int) {
	if pfs == nil {
		return
	}
	if pfs.Type&fsMainArchive != 0 && pfs.ArchiveName == "" {
		return
	}
	if pfs.Type&fsArchive != 0 && pfs.Name == "" {
		return
	}

	name := displayName(pfs)
	if pfs.Type&fsDirectory != 0 {
		fmt.Printf("   %-*s          <DIR>    %s\n", nameWidth, name, formatDosDateTime(pfs.Date, pfs.Time, pfs.When))
		return
	}

	fmt.Printf("   %-*s %11s bytes %s\n", nameWidth, name, longToString(uint64(pfs.Size), 11), formatDosDateTime(pfs.Date, pfs.Time, pfs.When))
}

func formatDosDateTime(date uint16, tim uint16, when time.Time) string {
	if date == 0 && tim == 0 && !when.IsZero() {
		date, tim = dosDateTime(when)
	}
	if date == 0 {
		return fmt.Sprintf("%-23.23s", "")
	}

	day := int(date & 0x1f)
	month := int((date >> 5) & 0x0f)
	year := int((date>>9)&0x7f) + 1980
	hour := int((tim >> 11) & 0x1f)
	minute := int((tim >> 5) & 0x3f)

	if month < 1 || month > 12 || day < 1 {
		return fmt.Sprintf("%-23.23s", "")
	}

	ampm := 'a'
	if hour >= 12 {
		hour -= 12
		ampm = 'p'
	}
	if hour == 0 {
		hour = 12
	}

	return fmt.Sprintf(" %2d:%02d %cm  %3s %2d %4d ", hour, minute, ampm, months[month], day, year)
}

func dosDateTime(t time.Time) (uint16, uint16) {
	if t.IsZero() {
		return 0, 0
	}
	y := t.Year()
	if y < 1980 {
		y = 1980
	}
	date := uint16((y-1980)<<9 | int(t.Month())<<5 | t.Day())
	tim := uint16(t.Hour()<<11 | t.Minute()<<5 | (t.Second() / 2))
	return date, tim
}

func longToString(v uint64, width int) string {
	s := fmt.Sprintf("%d", v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if len(s) < width {
		s = strings.Repeat(" ", width-len(s)) + s
	}
	return s
}
