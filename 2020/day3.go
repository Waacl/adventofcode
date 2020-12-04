package main

import (
	"fmt"
	"io/ioutil"
	"math"
	"strings"
)

const tree = "#"

type coordinates struct {
	right int
	down int
}

func main() {
	fmt.Println(task1(3, 1))
	fmt.Println(task2())
}

func task1(right int, down int) int {
	pos := 0.0
	treeCount := 0
	rowLen := 0.0

	for i, row := range getRows() {
		if i == 0 {
			rowLen = float64(len(row))
			continue
		}

		if i % down == 1 {
			continue
		}

		pos = pos + float64(right)

		if pos >= rowLen {
			repeat := math.Ceil(pos / (rowLen-1))
			row = strings.Repeat(row, int(repeat))
		}

		if string(row[int(pos)]) == tree {
			treeCount++
		}
	}

	return treeCount
}

func task2() int {
	slopes := []coordinates {
		{1,1},
		{3,1},
		{5,1},
		{7,1},
		{1,2},
	}

	res := 1

	for _, slope := range slopes {
		trees := task1(slope.right, slope.down)
		res = trees * res
	}

	return res
}

func getRows() []string {
	content, err := ioutil.ReadFile("day3.txt")
	if err != nil {
		fmt.Println(err)
	}

	return strings.Split(string(content), "\n")
}