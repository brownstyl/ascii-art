package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("proper usage: go run . <text>")
		return
	}
	text := os.Args[1]

	data, err := LoadBanner("standard.txt")
	if err != nil {
		fmt.Println("an error occured when reading from file")
	}
	display := GenerateArt(text, data)
	fmt.Print(display)

}
