package main

import (
	"fmt"
	"os"
	"strings"
	"github.com/Kamonaaa/Ascii-Art/art"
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

	if err := asciiart.ValidateInput(content); err != nil {
		fmt.Println("Error:", err)
		return
	}
	lines := asciiart.SlashNHandling(content)

	// Preparing and converting the lines of the banner files so that they can be used
	rawBanner, err := asciiart.ReadFile(bannerFile)
	if err != nil {
		fmt.Println("Error: could not read banner file —", err)
		return
	}
	if rawBanner == "" {
		fmt.Println("Error: The banner file is empty")
		return
	}
	charMap := asciiart.BuildBannerMap(rawBanner)

	// Printing the desired output
	fmt.Println(asciiart.OutPrint(charMap, lines))
}




