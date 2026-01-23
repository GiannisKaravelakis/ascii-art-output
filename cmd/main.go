package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"ascii-art-output/internal"
)

func main() {
	flagType := "standard"
	var argument string
	var subarg string
	var rgb_col internal.Color
	color_all := false

	// check if color flag has the correct format in argumemts
	for _, arg := range os.Args {
		if arg == "--color" || arg == "-color" {
			fmt.Println("Usage: go run . [OPTION] [STRING]\n\nEX: go run . --color=<color> <substring to be colored> \"something\"")
			os.Exit(1)
		}
	}
	color_value := flag.String("color", "", "set the color")

	// check if output flag has the correct format in argumemts
	for _, arg := range os.Args {
		if arg == "--output" || arg == "-output" {
			fmt.Println("Usage: go run . [OPTION] [STRING]\n\nEX: go run . --output=<fileName.txt> something standard")
			os.Exit(1)
		}
	}
	output_value := flag.String("output", "", "set the output file")

	flag.Parse()
	// if color flag has value, turn any value given to rgb format
	if *color_value != "" {
		col, err := internal.ParseColor(*color_value)
		if err != nil {
			fmt.Print(err)
			os.Exit(2)
		}
		rgb_col = col
	}

	// check if the number of arguments is correct
	if ((len(flag.Args()) > 2 || len(flag.Args()) == 0) && *color_value != "") || (len(flag.Args()) != 1 && *color_value == "") {
		fmt.Println("Invalid number of arguments. The program is made to run with one or two arguments.\nIf you want to give a substring to be colored, it should be the first argument and the second should be the string that you want to be manipulated.\nIf you want the whole string to be colored then you should provide only the string.")
		fmt.Println()
		fmt.Println("Usage: go run . [OPTION] [STRING]\n\nEX: go run . --color=<color> <substring to be colored> \"something\"")
		os.Exit(3)
	}

	// arguments initialization
	if *color_value == "" {
		argument = flag.Args()[0]
	} else {
		if len(flag.Args()) == 1 {
			argument = flag.Args()[0]
			color_all = true
		} else {
			subarg = flag.Args()[0]
			argument = flag.Args()[1]
		}
	}

	// check if arguments have invalid characters
	characters := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
	for _, ch := range argument {
		if !strings.Contains(characters, string(ch)) {
			fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
			os.Exit(4)
		}
	}
	if subarg != "" {
		for _, ch := range subarg {
			if !strings.Contains(characters, string(ch)) {
				fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
				os.Exit(4)
			}
		}
	}

	// asciiMap initialization
	asciiMap, err := internal.FileRead(flagType)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(5)
	}

	output := internal.TransformChar(argument, asciiMap, subarg, rgb_col, color_all)

	if *output_value != "" {
		if err := internal.WriteFile(*output_value, output); err != nil {
			fmt.Fprintln(os.Stderr, "write error:", err)
			os.Exit(6)
		}
	} else {
		fmt.Print(output)
	}
}
