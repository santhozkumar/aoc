package day2

import (
	"bytes"
	"container/ring"
	"fmt"
	"os"
	"slices"
)

const Day2File = "day2/day2.txt"

// const sample1File = "day2/sample1.txt"

// const sample2File = "day2/sample2.txt"

func part1(f []byte) int {

	keys := []string{"r", "o", "y", "g", "b", "v"}
	r := ring.New(6)
	for _, k := range keys {
		r.Value = k
		r = r.Next()
	}

	// part 1
	total := 0
	for _, b := range f {
		i := 0
		for {
			r = r.Next()
			i++
			if r.Value.(string) == string(b) {
				break
			}
		}
		total += i
	}
	fmt.Println("\nTotal moves:", total)
	return total
}

func Run() {
	fmt.Println("Day 2")
	f, err := os.ReadFile(Day2File)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	f = bytes.TrimRight(f, "\r\n")

	//part 2
	part1(f)

	part2(f)
}

func part2(f []byte) int {
	legend := map[rune]int{'r': 6, 'v': 5, 'b': 4, 'g': 3, 'y': 2, 'o': 1}
	cmp := func(a, b byte) int {
		var result int
		switch {
		case legend[rune(a)] < legend[rune(b)]:
			result = 1
		case legend[rune(a)] > legend[rune(b)]:
			result = -1
		default:
			result = 0
		}
		return result
	}
	slices.SortFunc(f, cmp)
	return part1(f)
}
