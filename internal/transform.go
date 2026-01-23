package internal

import (
	"fmt"
	"slices"
	"strings"
)

func TransformChar(argument string, asciiMap map[rune][]string, subarg string, rgb_col Color, color_all bool) string {
	var outputText strings.Builder
	var positional_map []int

	argumentSplit := strings.Split(argument, "\\n")
	colored_string := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", rgb_col.R, rgb_col.G, rgb_col.B)
	if color_all {
		outputText.WriteString(colored_string)
	}
	for _, splitted_argument := range argumentSplit {
		if len(splitted_argument) != 0 {
			if len(subarg) <= len(argument) && subarg != "" {
				positional_map = PositionalMap(splitted_argument, subarg)
			}
			for i := range 8 {
				flag := false

				for index, ch := range splitted_argument {
					if !flag && slices.Contains(positional_map, index) {
						rows := asciiMap[ch]
						if rows == nil {
							continue
						}
						outputText.WriteString(colored_string)
						outputText.WriteString(rows[i])
						if index != len(splitted_argument) {
							flag = true
						} else {
							outputText.WriteString("\x1b[0m")
						}
					} else if flag && !slices.Contains(positional_map, index) {
						rows := asciiMap[ch]
						if rows == nil {
							continue
						}
						outputText.WriteString("\x1b[0m")
						outputText.WriteString(rows[i])
						flag = false
					} else {
						rows := asciiMap[ch]
						if rows == nil {
							continue
						}
						outputText.WriteString(rows[i])
					}
				}
				if flag {
					outputText.WriteString("\x1b[0m")
				}
				if i != 7 {
					outputText.WriteByte('\n')
				}
			}
		}
		outputText.WriteByte('\n')
	}
	if color_all {
		outputText.WriteString("\x1b[0m")
	}
	return outputText.String()
}
