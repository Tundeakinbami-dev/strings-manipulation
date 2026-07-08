package main

import (
	"fmt"
	"os"
	"strings-manipulation/process"
)
func main() {
	defer fmt.Println("Go Reloaded is a command-line text processing program written in Go.")

	if len(os.Args) < 3 {
		fmt.Println("usage: go run main.go input.txt output.txt")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile) 
	if err != nil {
		fmt.Println("Error reading file", err)
		return
	}

	newData := string(data)
	newData = process.ConvertHex(newData)
	newData = process.ConvertBin(newData)
	newData = process.UpWord(newData)
	newData = process.LowWord(newData)
	newData = process.ConvertCap(newData)
	newData = process.FixPunctuation(newData)
	newData = process.FixArticles(newData)
	

	err = os.WriteFile(outputFile, []byte(newData), 0644) 
	if err != nil {
		fmt.Println("Error writing file", err)
		return
	}
	
	fmt.Println("Input.txt file has been created successfully and the modified text into the output")
}




