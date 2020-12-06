package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

func main() {
	fmt.Println(Day5Task1())
	fmt.Println(Day5Task2())
}

func Day5Task2() int {
	var seatIds []int
	for _, boardingPass := range getBoardingPasses() {
		currentSeatId := getSeatId(boardingPass)
		seatIds = append(seatIds, currentSeatId)
	}

	for i := 0; i <= 900; i++ {
		if !inSlice(seatIds, i) && inSlice(seatIds, i-1) && inSlice(seatIds, i+1) {
			return i
		}
	}

	return 0
}

func Day5Task1() int {
	seatId := 0
	for _, boardingPass := range getBoardingPasses() {
		currentSeatId := getSeatId(boardingPass)
		if currentSeatId > seatId {
			seatId = currentSeatId
		}
	}

	return seatId
}

func getSeatId(boardingPass string) int {
	lowRow := 0
	highRow := 127
	for i := 0; i <= 6; i++ {
		lowRow, highRow = getHalf(string(boardingPass[i]), lowRow, highRow, "F", "B")
	}

	lowSeat := 0
	highSeat := 7
	for i := 7; i <= 9; i++ {
		lowSeat, highSeat = getHalf(string(boardingPass[i]), lowSeat, highSeat, "L", "R")
	}

	return highRow * 8 + highSeat
}


func getHalf(index string, rowsLow int, rowsHigh int, low string, high string) (int, int) {
	lower := 0
	upper := 0
	switch index {
		case low:
			lower = rowsLow
			upper = (rowsHigh-rowsLow+1)/2-1+rowsLow
		case high:
			lower = (rowsHigh-rowsLow+1)/2+rowsLow
			upper = rowsHigh
	}
	return lower, upper
}

func inSlice(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func getBoardingPasses() []string {
	content, err := ioutil.ReadFile("day5.txt")
	if err != nil {
		fmt.Println(err)
	}
	return strings.Split(string(content), "\n")
}