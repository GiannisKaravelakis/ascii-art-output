package internal

import (
	"strings"
)

func TransformChar(argument string, asciiMap map[rune][]string) string {
	var outputText strings.Builder
	argumentSlpit := strings.Split(argument, "\\n")
	for _, argument := range argumentSlpit {
		if len(argument) != 0 {
			for i := range 8 {
				for _, ch := range argument {
					rows := asciiMap[ch]
					if rows == nil {
						continue
					}
					outputText.WriteString(rows[i])
				}
				if i != 7 {
					outputText.WriteByte('\n')
				}
			}
		}
		outputText.WriteByte('\n')

	}
	return outputText.String()
}
