package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Banner geometry: every printable ASCII character is 8 rows tall and is
// preceded by one blank separator line, so a character occupies 9 consecutive
// lines with its art starting on the second of them.
const (
	firstChar  = 32  // space
	lastChar   = 126 // tilde
	charHeight = 8
	blockSize  = charHeight + 1
)

// LoadBanners reads every *.txt file in dir and returns them keyed by file name
// without the extension.
func LoadBanners(dir string) (bannerSet, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.txt"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no banner files found in %q", dir)
	}

	set := make(bannerSet, len(paths))
	for _, path := range paths {
		banner, err := LoadBanner(path)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(filepath.Base(path), ".txt")
		set[name] = banner
	}
	return set, nil
}

// LoadBanner parses one banner file into a map of rune to its 8 art rows.
func LoadBanner(path string) (map[rune][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	banner := make(map[rune][]string, lastChar-firstChar+1)
	for ch := rune(firstChar); ch <= lastChar; ch++ {
		start := int(ch-firstChar)*blockSize + 1 // skip the separator line
		if start+charHeight > len(lines) {
			return nil, fmt.Errorf("%s: file is too short for character %q", path, ch)
		}
		rows := make([]string, charHeight)
		copy(rows, lines[start:start+charHeight])
		banner[ch] = rows
	}
	return banner, nil
}

// GenerateArt renders text using banner. Each input line becomes charHeight
// rows of output; empty input lines become a single empty output line.
func GenerateArt(text string, banner map[rune][]string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	var out strings.Builder
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			out.WriteString("\n")
			continue
		}

		for _, r := range line {
			if r < firstChar || r > lastChar {
				return "", fmt.Errorf("character %q is not printable ASCII, so it has no banner art", r)
			}
			if _, ok := banner[r]; !ok {
				return "", fmt.Errorf("character %q is missing from this banner", r)
			}
		}

		for row := 0; row < charHeight; row++ {
			for _, r := range line {
				out.WriteString(banner[r][row])
			}
			out.WriteString("\n")
		}
	}
	return out.String(), nil
}
