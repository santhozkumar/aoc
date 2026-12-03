package day1

import (
	"fmt"
	"log"
	"santhozkumar/aoc/common"
	"sort"
	"strconv"
)

// write the sort interface for the coutner
const Day1File = "day1/day1.txt"

func Run() {
	fmt.Println("Day 1")
	// Write a function that reads the input and return the iterator
	counter := make(map[int]int)
	scanner := common.FileScannerByLine(Day1File)
	for scanner.Scan() {
		line := scanner.Text()
		str, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		counter[str]++
	}

	keys := make([]int, 0, len(counter))
	for k := range counter {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] > counter[keys[j]]
	})

	top, bottom := 1, 1
	for i, k := range keys {
		if i < 3 {
			top *= k
		}
		if i >= len(keys)-3 {
			bottom *= k
		}
	}
	fmt.Println("Top 3 Multiplied:", top)
	fmt.Println("Bottom 3 Multiplied:", bottom)

}
