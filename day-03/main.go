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
	var grid [][]rune
	for _, row := range strings.Split(input, "\n") {
		grid = append(grid, []rune(row))
	}
	return grid
}

func main() {
	input := readInputString()
	grid := toGrid(input)
	log.Println(grid)
}
