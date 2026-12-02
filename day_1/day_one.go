package one

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func DayOne() {
	input, err := os.ReadFile("./day_1/input.txt")
	if err != nil {
		fmt.Printf("Error reading file %v", err)
	}
	text := string(input)

	lines := strings.Fields(text)

	nums := make([]int, 0, len(lines))

	for _, s := range lines {
		n, err := strconv.Atoi(s)
		if err != nil {
			log.Fatalf("bad number %q: %v", s, err)
		}
		nums = append(nums, n)
	}
	seen := make(map[int]int)
	for _, n := range nums {
		if seen[n] != n {
			seen[n] += 1
		}
	}
	freq := seen
	keys := make([]int, 0, len(freq))
	for k := range freq {
		keys = append(keys, k)
	}

	// Sort by frequency, highest first.
	// On equal frequency, the smaller value comes first, so the order is the same every run.
	sort.Slice(keys, func(i, j int) bool {
		if freq[keys[i]] != freq[keys[j]] {
			return freq[keys[i]] > freq[keys[j]]
		}
		return keys[i] < keys[j]
	})

	// Print the ranking
	for _, k := range keys {
		fmt.Printf("%d: %d\n", k, freq[k])
	}

	// Multiply the top three values
	product := keys[0] * keys[1] * keys[2]
	n := len(keys)
	lestCommonProduct := keys[n-1] * keys[n-2] * keys[n-3]
	fmt.Println("Top 3:", keys[:3], "Product:", product)
	fmt.Println("Bottom 3:", keys[n-3:], "Least Common Product:", lestCommonProduct)

}
