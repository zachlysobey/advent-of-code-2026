package main

import (
	"cmp"
	"log"
	"os"
	"slices"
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

	type idCount struct {
		id    int
		count int
	}
	var idCounts []idCount
	for id, count := range counts {
		idCounts = append(idCounts, idCount{id: id, count: count})
	}
	slices.SortFunc(idCounts, func(a, b idCount) int {
		return cmp.Compare(b.count, a.count)
	})
	if idCounts[2].count == idCounts[3].count {
		log.Fatal("top 3 most common ids tie found")
	}
	log.Printf("3 most common ids: %d, %d, %d", idCounts[0].id, idCounts[1].id, idCounts[2].id)
	mostCommonProduct := idCounts[0].id * idCounts[1].id * idCounts[2].id
	log.Printf("id product: %d", mostCommonProduct)

	slices.Reverse(idCounts)

	if idCounts[2].count == idCounts[3].count {
		log.Fatal("top 3 least common ids tie found")
	}

	log.Printf("3 least common ids: %d, %d, %d", idCounts[0].id, idCounts[1].id, idCounts[2].id)
	leastCommonProduct := idCounts[0].id * idCounts[1].id * idCounts[2].id
	log.Printf("id product: %d", leastCommonProduct)
}
