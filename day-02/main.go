package main

import (
	"log"
	"os"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputString := strings.TrimSpace(string(input))
	log.Println(inputString)
	previous := 'r' // initial position
	for _, current := range inputString {
		log.Printf("%c -> %c", previous, current)
		previous = current
	}
}
