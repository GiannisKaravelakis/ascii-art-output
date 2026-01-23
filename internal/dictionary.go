package internal

import (
	"bufio"
	"os"
)

func FileRead(flagType string) (map[rune][]string, error) {
	var file *os.File
	var err error

	switch flagType {
	case "shadow":
		file, err = os.Open("data/shadow.txt")
	case "thinkertoy":
		file, err = os.Open("data/thinkertoy.txt")
	default:
		file, err = os.Open("data/standard.txt")
	}

	if err != nil {
		return nil, err
	}
	defer file.Close()
	asciiMap, err := Dictionary(file)
	if err != nil {
		return nil, err
	}

	return asciiMap, nil
}

func Dictionary(file *os.File) (map[rune][]string, error) {
	characters := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

	scanner := bufio.NewScanner(file)
	current := 1
	possition := 0
	asciiMap := map[rune][]string{}

	// Skip the first empty line of the file
	scanner.Scan()

	// Start building the ascii map of each character in the order of the characters variable
	for scanner.Scan() {
		if current%9 != 0 {
			asciiMap[rune(characters[possition])] = append(asciiMap[rune(characters[possition])], scanner.Text())
			current++
		} else {
			possition++
			current++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return asciiMap, nil
}
