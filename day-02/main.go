package main

import (
	"log"
	"os"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputString := string(input)
	log.Println(inputString)
	var previous rune
	for i, current := range inputString {
		if i != 0 && i != len(inputString)-1 {
			log.Printf("%c -> %c", previous, current)
		}
		previous = current
	}
}
