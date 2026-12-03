package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("day03/input.txt")
	if err != nil {
		fmt.Println("Error occurred while opening input")
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	var grid []string

	for scanner.Scan() {
		row := strings.TrimSpace(scanner.Text())
		if row == "" {
			continue
		}
		// fmt.Println("row =", row)
		grid = append(grid, row)
	}

	// fmt.Println(len(grid), len(grid[0]))
	// for i, row := range grid {
	// 	fmt.Println(i, "th row = ", row)
	// }

	part1(grid)
	part2(grid)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error occurred while scanning the file")
		return
	}
}

func part2(grid []string) {
	R := len(grid)
	C := len(grid[0])

	// part 2 does not have larger constraints
	// it includes the rotation condition that squares that are rotated can be counted also
	// i think the loop structure can be the same
	// the 4 coordinates that we get in part1
	// rotating that square CW
	// each coordinate shifts by 1
	// a goes right by 1, b goes down by 1, c goes up by 1, d goes left by 1
	// so in the given area
	// a --- b
	// |	 |
	// |	 |
	// c --- d
	// we could scan all possible rotations and see if the square with this size in this area
	// is valid or not
	// just moving a rightward till b/d's col value should be enough i guess
	// we dont need to do more rotation than that (i hope so)

	count := 0
	for r := 0; r < R; r++ {
		for c := 0; c < C; c++ {
			topLeftR := r
			topLeftC := c
			for size := 1; r+size < R && c+size < C; size++ {
				bottomRightR := r + size
				bottomRightC := c + size

				ar := topLeftR
				ac := topLeftC
				br := topLeftR
				bc := bottomRightC
				cr := bottomRightR
				cc := topLeftC
				dr := bottomRightR
				dc := bottomRightC

				for ac < bottomRightC {
					a := grid[ar][ac]
					b := grid[br][bc]
					c := grid[cr][cc]
					d := grid[dr][dc]

					if a == b && b == c && c == d && a == '#' {
						count++
					}

					ac++
					br++
					cr--
					dc--
				}
			}
		}
	}

	fmt.Println(count)
}

func part1(grid []string) {
	R := len(grid)
	C := len(grid[0])

	// enumerate all possible coordinates of a square (top left is fixed, so bottom right is varying)
	// then check if its a valid square
	// once all possible bottom right coords for a fixed top left are done,
	// update top left corner and redo
	// this is brute force so might not work for part 2

	count := 0
	for r := 0; r < R; r++ {
		for c := 0; c < C; c++ {
			topLeftR := r
			topLeftC := c
			for size := 1; r+size < R && c+size < C; size++ {
				bottomRightR := r + size
				bottomRightC := c + size

				a := grid[topLeftR][topLeftC]
				b := grid[topLeftR][bottomRightC]
				c := grid[bottomRightR][topLeftC]
				d := grid[bottomRightR][bottomRightC]

				if a == b && b == c && c == d && a == '#' {
					// fmt.Println("a at ", topLeftR, topLeftC, " b at ", topLeftR, bottomRightC)
					// fmt.Println("c at ", bottomRightR, topLeftC, " d at ", bottomRightR, bottomRightC)
					// fmt.Println(string(a), " ", string(b))
					// fmt.Println(string(c), " ", string(d))
					count++
				}
			}
		}
	}

	fmt.Println(count)
}
