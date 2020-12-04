package main

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

func main() {
	res1, res2 := Check()
	fmt.Println("Result1:", res1, "Result2:", res2)
}

func Check() (int, int) {
	var validPasswordsPart1 int;
	var validPasswordsPart2 int;

	for _, row := range GetFileContent() {
		rowData := strings.Split(row, ":")

		password := rowData[1]
		rowData = strings.Split(string(rowData[0]), " ")
		char := rowData[1]
		minMax := strings.Split(rowData[0], "-")
		min, err := strconv.Atoi(minMax[0])
		max, err := strconv.Atoi(minMax[1])

		if err != nil {
			fmt.Println(err)
		}

		if isValidPart1(password, min, max, char) {
			validPasswordsPart1++
		}

		if isValidPart2(password, min, max, char) {
			validPasswordsPart2++
		}
	}

	return validPasswordsPart1, validPasswordsPart2
}

func isValidPart1(password string, min int, max int, char string) bool {
	occ := strings.Count(password, char)
	return occ >= min && occ <= max
}

func isValidPart2(password string, first int, second int, char string) bool {
	x := string(password[first]) == char
	y := string(password[second]) == char
	return  (x || y) && !(x && y)
}

func GetFileContent() []string {
	content, err := ioutil.ReadFile("day2.txt")
	if err != nil {
		fmt.Println(err)
	}

	return strings.Split(string(content), "\n")
}
