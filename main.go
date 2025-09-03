package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	result := ToCamelCase("the-stealth-warrior")
	fmt.Println(result)
}

func ToCamelCase(s string) string {
	s = strings.ReplaceAll(s, "_", "-")
	parts := strings.Split(s, "-")

	if len(parts) == 0 {
		return ""
	}

	result := parts[0]

	for _, word := range parts[1:] {
		if word == "" {
			continue
		}
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		result += string(runes)
	}

	return result
}
