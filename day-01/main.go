package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputString := string(input)
	idStrings := strings.Fields(inputString)
	log.Printf("id count: %d", len(idStrings))
	counts := make(map[int]int)
	for _, idString := range idStrings {
		id, err := strconv.Atoi(idString)
		if err != nil {
			log.Fatal(err)
		}
		counts[id]++
	}
	log.Printf("unique ids: %d", len(counts))
	log.Println(counts)
}
