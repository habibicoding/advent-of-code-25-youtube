package main

import (
	"advent-of-code-25-youtube/internal/util"
	"fmt"
	"log"
)

func main() {
	input, err := util.ReadInput("../advent-of-code-25-youtube/cmd/day01/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	rotations := parseInstructions(input)
	fmt.Println("The password for part 1 is: ", countDialPointsZero(rotations))
	fmt.Println("The password for part 2 is: ", countDialPointsAndPassedZero(rotations))
}
