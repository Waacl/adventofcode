package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

func main() {
	fmt.Println(Day6Task1())
	fmt.Println(Day6Task2())
}

func Day6Task1() int {
	var sum int
	for _, group := range getGroups() {
		var uniqueAnswers []int32
		for _, answer := range group {
			if answer != 10 && !answerInSlice(uniqueAnswers, answer) {
				uniqueAnswers = append(uniqueAnswers, answer)
			}
		}

		sum = sum + len(uniqueAnswers)
	}
	return sum
}

func Day6Task2() int {
	var sum int
	for _, group := range getGroups() {
		var sameAnswers = map[int32]int{}
		for _, answer := range group {
			sameAnswers[answer] += 1
		}

		for _, count := range sameAnswers {
			if count == len(strings.Split(group, "\n")) {
				sum = sum+1
			}
		}
	}
	return sum
}

func answerInSlice(slice []int32, answer int32) bool {
	for _, sliceAnswer := range slice {
		if sliceAnswer == answer {
			return true
		}
	}
	return false
}

func getGroups() []string {
	content, err := ioutil.ReadFile("day6.txt")
	if err != nil {
		fmt.Println(err)
	}
	return strings.Split(string(content), "\n\n")
}