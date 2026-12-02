package main

import (
	"fmt"
	"maps"
	"os"
	"strings"
	"slices"
	"strconv"
)

func main() {
	content, err := os.ReadFile("day1.txt")
	if err != nil {
		panic(err)
	}

	seen := make(map[int]int)
	
	for _, line := range strings.Fields(string(content)) {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		seen[n]++
	}

	keys := slices.Sorted(maps.Keys(seen))

	count := 1

	for i := 0; i < 3; i++ {
		count *= seen[keys[i]]
	}

	fmt.Printf("count : %d\n", count)
}

