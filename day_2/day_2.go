package day2

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const colors = "roygbv"

func distance(program string) int {
	pos := 0 
	total := 0
	for _, c := range program {
		target := strings.IndexRune(colors, c)
		if target < 0 {
			continue 
		}
		step := (target-pos+5)%6 + 1 
		total += step
		pos = target
	}
	return total
}
func part2(program string) int {
	var count [6]int 
	for _, c := range program {
		if i := strings.IndexRune(colors, c); i >= 0 {
			count[i]++
		}
	}
	pos, total := 0, 0
	for n := len(program); n > 0; n-- {
		for d := 6; d >= 1; d-- {
			t := (pos + d) % 6
			if count[t] > 0 {
				count[t]--
				total += d
				pos = t
				break
			}
		}
	}
	return total
}
func FulminatingFarmland() {
	input, err := os.ReadFile("./day_2/input.txt")
	if err != nil {
		log.Fatalf("Error reaading file: %v", err)
	}

	fmt.Println(part2(strings.TrimSpace(string(input))))

}
