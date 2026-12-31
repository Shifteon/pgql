//go:build !js

package main

import (
	"fmt"
	"grainql/compiler"
	"os"

	"github.com/antlr4-go/antlr/v4"
)

func cli() {
	usageString := "usage: grainql compile <filepath>"

	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "%v\n", usageString)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "compile":
		/*
			Now that wil are compiling, we need to get the file and then read it
			To get the file it seems like maybe we either use a flag or a command line argument
		*/
		filePath := os.Args[2]
		if filePath == "" {
			fmt.Fprintf(os.Stderr, "Invalid: Missing filepath.\nUsage: %v\n", usageString)
			os.Exit(1)
		}

		inputStream, err := antlr.NewFileStream(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to parse input! Error: %v\n", err)
			os.Exit(1)
		}
		result, err := compiler.Compile(inputStream)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Falied to compile! Error: %v", err)
		}
		fmt.Println(result)
	default:
		fmt.Fprintf(os.Stderr, "Unknown argument %v. Expected 'compile'\n", os.Args[1])
		os.Exit(1)
	}
}

func main() {
	cli()
}
