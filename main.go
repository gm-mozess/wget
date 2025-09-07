package main

import (
	"fmt"
	"os"

	"wget/internal"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: go run . <url>")
		os.Exit(1)
	}
	link := args[1]

	// Call the corrected downloader
	err := internal.Downloader(link)
	if err != nil {
		fmt.Println("Error:", err)
	}
}

