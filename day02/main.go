package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	content, err := os.ReadFile("day02/input.txt")
	if err != nil {
		fmt.Println("Error occurred while opening input")
		return
	}

	part1(content)
	part2(content)
}

func part2(content []byte) {
	seq := "roygbv"
	mp := make(map[rune]int)

	for i, j := 0, 0; j < len(seq); j++ {
		mp[rune(seq[i])] = len(seq) - j
		i = (i - 1 + len(seq)) % len(seq)
	}

	// fmt.Println(mp)
	// for _, c := range seq {
	// 	fmt.Print(string(c), ":", mp[c], ", ")
	// }
	// fmt.Println()

	// from calc
	// newseq is rvbgyo
	// fill as many r's, then v's, and so on
	newseq := "rvbgyo"

	program := string(content)
	freqmap := make(map[rune]int)
	for _, c := range program {
		freqmap[c]++
	}

	// for _, c := range program {
	// 	fmt.Print(string(c), ":", freqmap[c], ", ")
	// }
	// fmt.Println()

	// d := 0
	// for _, c := range newseq {
	// 	p := freqmap[c] * mp[c]
	// 	fmt.Println(string(c), "freq = ", freqmap[c], " weight = ", mp[c], " product = ", p)
	// 	d += p
	// }

	// fmt.Println(d)

	rearrprogram := ""
	for _, c := range newseq {
		cur := strings.Repeat(string(c), freqmap[c])
		rearrprogram += cur
	}

	fmt.Println(rearrprogram)

	part1([]byte(rearrprogram))
}

func part1(content []byte) {
	seq := "roygbv"
	mp := make(map[rune]int)

	for i, c := range seq {
		mp[c] = i
	}

	program := string(content)

	pos := 0
	d := 0
	for i, c := range program {
		if i == len(program) {
			break
		}
		target := mp[c]
		inc := 0
		if target > pos {
			inc = target - pos
		} else if target < pos {
			inc = len(seq) - (pos - target)
		} else {
			inc = len(seq)
		}
		fmt.Println("pos idx = ", pos, " pos = ", string(seq[pos]), " target idx = ", target, " target = ", string(seq[target]), " inc = ", inc)
		d += inc
		pos = target
	}

	fmt.Println(d)
}
