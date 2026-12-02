package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input/part_1")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	counts := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		line := strings.TrimSpace(text)
		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Printf("Warning: is not valid number (%q): %v\n", text, err)
			continue
		}

		if _, ok := counts[num]; !ok {
			counts[num] = 1
			continue
		}

		counts[num] += 1
	}

	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a, b int) int {
		if c := cmp.Compare(counts[a], counts[b]); c != 0 {
			return c * (-1)
		}
		return cmp.Compare(a, b)
	})

	res_first := 1
	res_last := 1

	if len(keys) >= 3 {
		first := keys[:3]

		for _, v := range first {
			res_first *= v
		}

		fmt.Println(res_first)

		last := keys[len(keys)-3:]
		for _, v := range last {
			res_last *= v
		}

		fmt.Println(res_last)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
