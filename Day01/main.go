package main

import (
	"advent-of-code-2026/pkg/pq"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Pair struct {
	Key  int
	Freq int
}

func main() {
	/*
		So I have been given a big list of ids
		I want to find the top 3 most frequent ids
		Multiply them
		Print the result
	*/

	// First scan the file
	// For smaller files, use os.ReadFile to read entire file at once into a byte slice ([]byte)
	// content, err := os.ReadFile("input.txt")
	// fmt.Println(string(content))

	// For larger files, read line by line using os.Open and bufio.NewScanner
	file, err := os.Open("day01/input.txt")
	if err != nil {
		fmt.Println("Error occurred while opening input")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var ids []int
	for scanner.Scan() {
		// TrimSpace handles trailing spaces or Windows \r characters
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines so they don't trigger a parsing error
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Error occurred while converting to int")
			return
		}

		ids = append(ids, id)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error occurred while scanning the file")
		return
	}

	// Then process it
	idfreqs := make(map[int]int)
	for _, id := range ids {
		idfreqs[id] = idfreqs[id] + 1
	}

	// max heap for part 1 uses >
	maxpq := pq.New(func(a, b Pair) bool {
		return a.Freq > b.Freq
	})

	// min heap for part 2 uses <
	minpq := pq.New(func(a, b Pair) bool {
		return a.Freq < b.Freq
	})

	for id, freq := range idfreqs {
		maxpq.Push(Pair{Key: id, Freq: freq})
		minpq.Push(Pair{Key: id, Freq: freq})
	}

	// Then print it
	part1 := -1
	a := maxpq.Pop()
	b := maxpq.Pop()
	c := maxpq.Pop()
	fmt.Println("Part 1 = ", a, b, c)
	part1 = a.Key * b.Key * c.Key
	fmt.Println(part1)

	part2 := -1
	d := minpq.Pop()
	e := minpq.Pop()
	f := minpq.Pop()
	fmt.Println("Part 2 = ", d, e, f)
	part2 = d.Key * e.Key * f.Key

	fmt.Println(part2)
}
