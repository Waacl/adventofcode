package main

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

func main() {
	numbers, err := ReadIntegersFromFile();
	if err != nil {
		println(err)
	}

	fmt.Println(Part1(numbers))
	fmt.Println(Part2(numbers))
}

func Part1(numbers []int) int {
	result := 0
	for _, number := range numbers {
		search := 2020 - number

		if Contains(search, numbers) {
			result = search * number
			break
		}
	}

	return result
}

func Part2(numbers []int) int {
	for _, a := range numbers {
		for _, b := range numbers {
			for _, c := range numbers {
				if a + b + c == 2020 {
					return a * b * c
				}
			}
		}
	}

	return 0
}

func ReadIntegersFromFile() ([]int, error) {
	var result []int
	content, err := ioutil.ReadFile("day1.txt")
	if err != nil {
		return result, err
	}
	numbers := strings.Split(string(content), "\n")
	for _, number := range numbers {
		number, err := strconv.Atoi(number)
		if err != nil {
			return result, err
		}
		result = append(result, number)
	}
	return result, err
}

func Contains(needle int, haystack []int) bool {
	for _, a := range haystack {
		if a == needle {
			return true
		}
	}
	return false
}
