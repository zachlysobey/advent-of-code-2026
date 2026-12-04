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

func countSquares(grid [][]rune) int {
	count := 0
	gridSize := len(grid)
	for i, row := range grid {
		for j, maybeTl := range row {
			if maybeTl != '#' {
				continue
			}
			for k := j + 1; k < len(row); k++ {
				maybeTr := row[k]
				if maybeTr != '#' {
					continue
				}
				// log.Printf("(%d,%d)-(%d,%d) maybe top edge", i, j, i, k)
				edgeSize := k - j
				bottomRow := i + edgeSize
				if bottomRow >= gridSize {
					continue
				}
				maybeBl := grid[bottomRow][j]
				maybeBr := grid[bottomRow][k]
				if maybeBl != '#' || maybeBr != '#' {
					continue
				}
				// log.Printf("(%d,%d)-(%d,%d) (%d,%d)-(%d,%d)", i, j, i, k, bottomRow, j, bottomRow, k)
				count++
			}
		}
	}
	return count
}

func main() {
	input := readInputString()
	grid := toGrid(input)
	count := countSquares(grid)
	log.Println(count)
}
