package asciiart

import ("strings"
		"fmt")

func ValidateInput(content string) error {
	stripped := strings.ReplaceAll(content, `\n`, "")
	for i := range len(stripped) {
		b := stripped[i]
		if b < ' ' || b > '~' {
			return fmt.Errorf("please use only printable ASCII characters (space to ~)")
		}
	}
	return nil
}
