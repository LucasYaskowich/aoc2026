package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	filePath := os.Args[1]

	raw, err := os.ReadFile(filePath)
	if err != nil {
		os.Exit(1)
	}

	ins := strings.TrimSpace(string(raw))

	lst := []string{"r", "o", "y", "g", "b", "v"}
	cur_col := "r"
	cur_ins := 0
	distance := 0

	i := 0
	for i < len(ins) {
		cur_ins = ins[0]

		distance += strings.IndexByte(lst, cur_ins)
		cur_col = string(ins[0])
		ins = ins[1:]
	}

	fmt.Println("distance: %s", distance)
}
