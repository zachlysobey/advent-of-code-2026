package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type pair struct{ from, to rune }

var distances = map[pair]int{
	{'r', 'o'}: 1,
	{'r', 'y'}: 2,
	{'r', 'g'}: 3,
	{'r', 'b'}: 4,
	{'r', 'v'}: 5,
	{'r', 'r'}: 6,
	{'o', 'y'}: 1,
	{'o', 'g'}: 2,
	{'o', 'b'}: 3,
	{'o', 'v'}: 4,
	{'o', 'r'}: 5,
	{'o', 'o'}: 6,
	{'y', 'g'}: 1,
	{'y', 'b'}: 2,
	{'y', 'v'}: 3,
	{'y', 'r'}: 4,
	{'y', 'o'}: 5,
	{'y', 'y'}: 6,
	{'g', 'b'}: 1,
	{'g', 'v'}: 2,
	{'g', 'r'}: 3,
	{'g', 'o'}: 4,
	{'g', 'y'}: 5,
	{'g', 'g'}: 6,
	{'b', 'v'}: 1,
	{'b', 'r'}: 2,
	{'b', 'o'}: 3,
	{'b', 'y'}: 4,
	{'b', 'g'}: 5,
	{'b', 'b'}: 6,
	{'v', 'r'}: 1,
	{'v', 'o'}: 2,
	{'v', 'y'}: 3,
	{'v', 'g'}: 4,
	{'v', 'b'}: 5,
	{'v', 'v'}: 6,
}

var optimizedOrder = "rvbgyo"

func readInputString() string {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	return strings.TrimSpace(string(input))
}

func calculateDistance(inputString string) int {
	previous := 'r' // initial position
	var distance int
	for _, current := range inputString {
		distance += distances[pair{previous, current}]
		previous = current
	}
	return distance
}

func reorderWaypoints(inputString string) string {
	count := make(map[rune]int)
	for _, color := range inputString {
		count[color] += 1
	}
	var sb strings.Builder
	for _, r := range optimizedOrder {
		sb.WriteString(strings.Repeat(string(r), count[r]))
	}
	return sb.String()
}

func main() {
	inputString := readInputString()
	distance := calculateDistance(inputString)
	fmt.Printf("distance: %d\n", distance)
	reordered := reorderWaypoints(inputString)
	log.Printf("reordered: %s", reordered)
	reorderedDistance := calculateDistance(reordered)
	fmt.Printf("reordered: %d\n", reorderedDistance)
}
