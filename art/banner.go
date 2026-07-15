package asciiart

import ("os" 
	"strings")

func ReadFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	return string(data), err
}


func BuildBannerMap(content string) map[byte][8]string {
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