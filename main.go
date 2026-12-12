package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Once-1296/AoC_2026/days/day1"
	"github.com/Once-1296/AoC_2026/days/day10"
	"github.com/Once-1296/AoC_2026/days/day10alt"
	"github.com/Once-1296/AoC_2026/days/day11"
	"github.com/Once-1296/AoC_2026/days/day12"
	"github.com/Once-1296/AoC_2026/days/day2"
	"github.com/Once-1296/AoC_2026/days/day3"
	"github.com/Once-1296/AoC_2026/days/day4"
	"github.com/Once-1296/AoC_2026/days/day5"
	"github.com/Once-1296/AoC_2026/days/day6"
	"github.com/Once-1296/AoC_2026/days/day7"
	"github.com/Once-1296/AoC_2026/days/day8"
	"github.com/Once-1296/AoC_2026/days/day9"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a day number as an argument.")
		return
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > 25 {
		fmt.Println("Invalid day number. Please provide a number between 1 and 25.")
		return
	}

	inputFile := fmt.Sprintf("inputs/day%d.txt", day)
	inputData, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file for day %d: %v\n", day, err)
		return
	}

	input := strings.TrimSpace(string(inputData))
	switch day {
	case 1:
		day1.Part1(input)
		day1.Part2(input)
	case 2:
		day2.Part1(input)
		day2.Part2(input)
	case 3:
		day3.Part1(input)
		day3.Part2(input)
	case 4:
		day4.Part1(input)
		day4.Part2(input)
	case 5:
		day5.Part1(input)
		day5.Part2(input)
	case 6:
		day6.Part1(input)
		day6.Part2(input)
	case 7:
		day7.Part1(input)
		day7.Part2(input)
	case 8:
		day8.Part1(input)
		day8.Part2(input)
	case 9:
		day9.Part1(input)
		day9.Part2(input)
	case 10:
		day10alt.Part1(input)
		day10alt.Part2(input)
		day10.Part1(input)
		day10.Part2(input)
	case 11:
		day11.Part1(input)
		day11.Part2(input)
	case 12:
		day12.Part1(input)
		day12.Part2(input)
	default:
		fmt.Printf("Day %d is not implemented yet.\n", day)
	}
}

