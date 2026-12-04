package day3

import "testing"

func TestRunPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "contains-5-squares",
			input: `
#.#.#
.....
#.#.#
.....
#.#.#
`,
			expected: 5,
		},
		{
			name: "contains-2-squares-A",
			input: `
#..#
.##.
.##.
#..#
`,
			expected: 2,
		},
		{
			name: "contains-2-squares-B",
			input: `
#...#
.....
..#.#
.....
#.#.#
`,
			expected: 2,
		},
		{
			name: "contains-2-squares-C",
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#			
`,
			expected: 2,
		},
		{
			name: "contains-2-squares-D",
			input: `
.##..
.##.#
.....
#.##.
..##.			
`,
			expected: 2,
		},
		{
			name: "contains-30-squares",
			input: `
#####
#####
#####
#####
#####			
`,
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := countSquares(tt.input)

			if actual != tt.expected {
				t.Fatalf("%s failed. Actual = %d, Expected %d", tt.name, actual, tt.expected)
			}
		})
	}
}
