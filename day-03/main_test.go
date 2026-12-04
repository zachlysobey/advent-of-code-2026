package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name string
		rows []string
		want int
	}{
		{
			name: "one square: large, corners only",
			rows: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			name: "one square: offset from the edges",
			rows: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			want: 1,
		},
		{
			name: "one square: 1x1",
			rows: []string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			want: 1,
		},
		{
			name: "one square: among extra trees",
			rows: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 1,
		},
		{
			name: "two squares: 3x3 and 1x1 sharing corners",
			rows: []string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			want: 2,
		},
		{
			name: "two squares: diagonal chain",
			rows: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			},
			want: 2,
		},
		{
			name: "two squares: 7x7",
			rows: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			want: 2,
		},
		{
			name: "two squares: scattered",
			rows: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			want: 2,
		},
		{
			name: "five squares: four small and one large",
			rows: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		{
			name: "thirty squares: full 5x5",
			rows: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := toGrid(strings.Join(tt.rows, "\n"))
			if got := countSquares(grid); got != tt.want {
				t.Errorf("countSquares() = %d, want %d", got, tt.want)
			}
		})
	}
}
