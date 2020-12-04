package main

import (
	"fmt"
	"io/ioutil"
	"regexp"
	"strings"
)

func main() {
	fmt.Println(Task1())
	fmt.Println(Task2())
}

func Task1() int {
	pattern := "(byr:)|(iyr:)|(eyr:)|(hgt:)|(hcl:)|(ecl:)|(pid:)"
	return CheckPassports(pattern)
}

func Task2() int {
	byr := `(byr:\b(19[2-9][0-9]|200[0-2])\b)` // (Birth Year) - four digits; at least 1920 and at most 2002.
	iyr := `(iyr:\b(201[0-9]|2020)\b)` // (Issue Year) - four digits; at least 2010 and at most 2020.
	eyr := `(eyr:\b(202[0-9]|2030)\b)` // (Expiration Year) - four digits; at least 2020 and at most 2030.
	hgt := `(hgt:\b(1[5-8][0-9]cm|19[0-3]cm)\b)|(hgt:\b(59in|6[0-9]in|7[0-6]in)\b)` // (Height) - a number followed by either cm or in:
																					//If cm, the number must be at least 150 and at most 193.
																					//If in, the number must be at least 59 and at most 76.
	hcl := `(hcl:#[0-9a-f]{6})` // (Hair Color) - a # followed by exactly six characters 0-9 or a-f.
	ecl := `(ecl:(\bamb|blu|brn|gry|grn|hzl|oth\b))` // (Eye Color) - exactly one of: amb blu brn gry grn hzl oth.
	pid := `(pid:\b([0-9]{9})\b)` // (Passport ID) - a nine-digit number, including leading zeroes.
	pattern := byr + "|" + iyr + "|" + eyr + "|" + hgt + "|" + hcl + "|" + ecl + "|" + pid
	return CheckPassports(pattern)
}

func CheckPassports(pattern string) int {
	validPassports := 0
	for _, passport := range GetPassports() {
		r := regexp.MustCompile(pattern)
		if len(r.FindAllString(passport, -1)) == 7 {
			validPassports++
		}
	}

	return validPassports
}

func GetPassports() []string {
	content, err := ioutil.ReadFile("day4.txt")
	if err != nil {
		fmt.Println(err)
	}
	return strings.Split(string(content), "\n\n")
}