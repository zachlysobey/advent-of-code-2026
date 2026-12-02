package main

import (
	"log"
	"os"
	"strings"
)

func readInputString() string {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	return strings.TrimSpace(string(input))
}

func main() {
	input := readInputString()
	log.Println(input)
}
