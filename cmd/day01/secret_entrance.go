package main

import (
	"regexp"
	"strconv"
	"strings"
)

const zeroPos = 0
const lastPos = 99
const allHundredPos = 100
const moveOneStep = 1

type Rotator struct {
	direction string
	steps     int
}

func parseInstructions(input string) []Rotator {
	instructions := make([]Rotator, 0, 100)
	regex := regexp.MustCompile(`([A-Z])(\d+)`)
	lines := strings.Split(input, "\n")
	const charIdx = 1
	const stepsIdx = 2
	for _, line := range lines {
		matches := regex.FindStringSubmatch(line)
		if matches != nil {
			letter := matches[charIdx]
			steps, _ := strconv.Atoi(matches[stepsIdx])
			instructions = append(instructions, Rotator{letter, steps})
		}
	}
	return instructions
}

func countDialPointsZero(rotations []Rotator) int {
	dialPos := 50
	counter := 0

	for _, rotator := range rotations {
		twoDigitNum := rotator.steps % allHundredPos
		if rotator.direction == "R" {
			if (twoDigitNum + dialPos) > lastPos {
				dialPos = (twoDigitNum + dialPos) - moveOneStep
				dialPos = dialPos - lastPos
			} else {
				dialPos += twoDigitNum
			}
		} else {
			if (dialPos - twoDigitNum) < zeroPos {
				dialPos = (dialPos - twoDigitNum) + moveOneStep
				dialPos = dialPos + lastPos
			} else {
				dialPos -= twoDigitNum
			}
		}
		if dialPos == zeroPos {
			counter++
		}
	}
	return counter
}

func countDialPointsAndPassedZero(rotations []Rotator) int {
	dialPos := 50
	counter := 0
	for _, rotator := range rotations {
		if rotator.direction == "R" {
			counter += (dialPos + rotator.steps) / allHundredPos
			dialPos = (dialPos + rotator.steps) % allHundredPos
		} else {
			startPos := dialPos
			if dialPos == zeroPos {
				startPos = allHundredPos
			}
			if rotator.steps >= startPos {
				counter += moveOneStep + (rotator.steps-startPos)/allHundredPos
			}
			dialPos = (dialPos - (rotator.steps % allHundredPos) + allHundredPos) % allHundredPos
		}
	}
	return counter
}
