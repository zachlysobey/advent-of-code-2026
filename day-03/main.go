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

func toGrid(input string) [][]rune {
	return [][]rune{
		{'#', '#'},
		{'#', '#'},
	}
}

func main() {
	input := readInputString()
	grid := toGrid(input)
	log.Println(grid)
}
