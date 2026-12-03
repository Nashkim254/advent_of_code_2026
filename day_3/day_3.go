package day3

import (
	"fmt"
	"log"
	"os"
	"strings"
)
func countAllSquares(grid []string) int {
	rows, cols := len(grid), len(grid[0])
	tree := func(r, c int) bool {
		return r >= 0 && r < rows && c >= 0 && c < cols && grid[r][c] == '#'
	}
	count := 0
	for r := range rows {
		for c := range cols {
			if grid[r][c] != '#' {
				continue
			}
			for dc := 1; dc < cols; dc++ {
				for dr := range rows {
					if tree(r+dr, c+dc) && 
						tree(r+dc, c-dr) && 
						tree(r+dr+dc, c+dc-dr) {
						count++
					}
				}
			}
		}
	}
	return count
}
func countSquares(grid []string)int{
	rows := len(grid)
	count := 0
	for r := range rows {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] != '#' { 
				continue
			}
			for k := 1; r+k < rows && c+k < len(grid[r]); k++ {
				if grid[r][c+k] == '#' && 
					grid[r+k][c] == '#' && 
					grid[r+k][c+k] == '#' {
					count++
				}
			}
		}
	}
	return count
}

func FroggyForest(){
	input, err := os.ReadFile("./day_3/input.txt")
	if err != nil{
		log.Fatalf("Cannot read file: %d", err)
	}
	text := strings.ReplaceAll(string(input), "\r", "")
	grid := strings.Split(strings.TrimSpace(text), "\n")
	fmt.Println(countAllSquares(grid))
	
	
}