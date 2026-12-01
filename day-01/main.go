package main

import (
	"log"
	"os"
	"strings"
	"strconv"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputString := string(input)
	log.Println(inputString)
	idStrings := strings.Fields(string(input))
	log.Printf("id count: %d", len(idStrings))
	counts := make(map[int]int)
	for _, idString := range idStrings {
		id, err := strconv.Atoi(idString)
		if err != nil {
			log.Fatal(err)
		}
		counts[id]++
	}
	log.Println(counts)
}
