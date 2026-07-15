package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Accept 1 or 2 args: optional --banner=<name> flag + the string
	args := os.Args
	bannerFile := "standard.txt"

	switch len(args) {
	case 2:
		// go run . "string"
	case 3:
		// go run . "string" --banner=shadow
		if after, ok := strings.CutPrefix(args[2], "--banner="); ok {
			bannerFile = after + ".txt"
		} else {
			fmt.Println("Usage: go run <filename>.go \"string\" [--banner=<standard|shadow|thinkertoy>]")
			return
		}
	default:
		fmt.Println("Usage: go run <filename>.go \"string\" [--banner=<standard|shadow|thinkertoy>]")
		return
	}
	// Validate and slahNhandling for the given string
	content := args[1]

	if err := validateInput(content); err != nil {
		fmt.Println("Error:", err)
		return
	}
	lines := slashNHandling(content)

	// Preparing and converting the lines of the banner files so that they can be used
	rawBanner, err := readFile(bannerFile)
	if err != nil {
		fmt.Println("Error: could not read banner file —", err)
		return
	}
	if rawBanner == "" {
		fmt.Println("Error: The banner file is empty")
		return
	}
	charMap := buildBannerMap(rawBanner)

	// Printing the desired output
	outPrint(charMap, lines)
}

// validateInput rejects any character outside the printable ASCII range (32–126).
func validateInput(content string) error {
	stripped := strings.ReplaceAll(content, `\n`, "")
	for i := range len(stripped) {
		b := stripped[i]
		if b < ' ' || b > '~' {
			return fmt.Errorf("please use only printable ASCII characters (space to ~)")
		}
	}
	return nil
}

// slashNHandling splits the input on the literal two-character sequence \n.
func slashNHandling(content string) []string {
	return strings.Split(content, `\n`)
}

// readFile reads and returns the entire content of the named file.
func readFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	return string(data), err
}

// buildBannerMap parses the banner file into a map from byte → [8]lines.
//changed map[rune][]string to map[byte][8]string to reduce allocations and improve performance (101 allocations to 13 allocations)
//preallocated 95 buuckets for even lowered allocations from 13 to 6
func buildBannerMap(content string) map[byte][8]string {
	// Normalise Windows line endings once, up-front.
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	charMap := make(map[byte][8]string, 95) 

	for ch := ' '; ch <= '~'; ch++ {
		offset := int(ch-' ') * 9 + 1
		rows := [8]string(lines[offset : offset+8])
		charMap[byte(ch)] = rows
	}

	return charMap
}


func outPrint(charMap map[byte][8]string, lines []string) {
	var sb strings.Builder
	li := []string{}
	if len(lines) == 0 {
		return
	} else {
		for i, line := range lines {
			if line != "" {
				li = lines
				break
			} else if i == len(lines)-1 && line == "" {
				li = lines[0 : len(lines)-1]
			}
		}
	}

	for _, line := range li {
		if line == "" {
			fmt.Println()
			continue
		}
		// Print 8 rows for this line of text
		for row := range 8 {
			sb.Reset() // reuse the same builder — no reallocation between rows
			for _, ch := range line {
				sb.WriteString(charMap[byte(ch)][row])
			}
			fmt.Println(sb.String())
		}
	}
}

