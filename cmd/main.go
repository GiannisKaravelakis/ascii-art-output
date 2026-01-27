package main

import (
	"flag"
	"fmt"
	"os"

	"ascii-art-output/internal"
)

func main() {
	var bannerFlag string
	var argument string

	// check if output flag has the correct format in argumemts
	for _, arg := range os.Args {
		if arg == "--output" || arg == "-output" {
			fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --output=<fileName.txt> something standard")
			os.Exit(1)
		}
	}
	output_value := flag.String("output", "", "set the output file")

	flag.Parse()

	if len(flag.Args()) > 2 || len(flag.Args()) < 1 {
		fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nEX: go run ./cmd --output=<fileName.txt> something standard")
		os.Exit(1)
	} else if len(flag.Args()) == 2 {
		argument = flag.Args()[0]
		switch flag.Args()[1] {
		case "standard":
			bannerFlag = "standard"
		case "shadow":
			bannerFlag = "shadow"
		case "thinkertoy":
			bannerFlag = "thinkertoy"
		default:
			fmt.Println("Usage: go run ./cmd [OPTION] [STRING] [BANNER] \n\nEX: go run ./cmd --output=<fileName.txt> something standard")
			fmt.Println("\nThe acceptable banner options are: standard, shadow or thinkertoy!")
			os.Exit(2)
		}
	} else {
		bannerFlag = "standard"
		argument = flag.Args()[0]
	}

	for _, char := range argument {
		if char < ' ' || char > '~' {
			fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
			os.Exit(3)
		}
	}

	asciiMap, err := internal.FileRead(bannerFlag)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	output := internal.TransformChar(argument, asciiMap)

	if *output_value != "" {
		if err := internal.WriteFile(*output_value, output); err != nil {
			fmt.Fprintln(os.Stderr, "write error:", err)
			os.Exit(6)
		}
	} else {
		fmt.Print(output)
	}
}
