package asciiart

import "strings"

func SlashNHandling(content string) []string {
	return strings.Split(content, `\n`)
}


func OutPrint(charMap map[byte][8]string, lines []string) string {
	var output strings.Builder
	var row strings.Builder

	li := []string{}
	if len(lines) == 0 {
		return ""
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
			output.WriteString("\n")
			continue
		}
		for r := range 8 {
			row.Reset()
			for _, ch := range line {
				row.WriteString(charMap[byte(ch)][r])
			}
			output.WriteString(row.String())
			output.WriteString("\n")
		}
	}

	return output.String()
}
