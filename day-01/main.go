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
	inputString := string(input)
	log.Println(inputString)
	ids := strings.Fields(string(input))
	log.Printf("id count: %d", len(ids))
}
