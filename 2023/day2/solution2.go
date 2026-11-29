package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputDay string

func main() {
	partTwo()
	partOne()
}

func parsing() [][][]int {
	var games = strings.Split(inputDay, "\n")
	var L = make([][][]int, 0, 5)
	for _, game := range games[:len(games)-1] {
		var gameandrounds = strings.Split(game, ":")
		//var id = gameandrounds[0][5:]
		var rounds = strings.Split(gameandrounds[1], ";")
		var tirages = make([][]int, 0, 5)
		for _, round := range rounds {
			var colors = strings.Split(round, ",")
			var tirage = make([]int, 3)
			for _, color := range colors {
				var T = strings.Split(color, " ")
				var quantity, _ = strconv.Atoi(T[1])
				var colorname = T[2]
				if colorname == "red" {
					tirage[0] = quantity
				}
				if colorname == "green" {
					tirage[1] = quantity
				}
				if colorname == "blue" {
					tirage[2] = quantity
				}
			}
			tirages = append(tirages, tirage)
		}
		L = append(L, tirages)

	}
	return L
}

func partOne() {
	L := parsing()
	s := 0
	for i := range L {
		var valid = true
		for j := range L[i] {
			if L[i][j][0] > 12 || L[i][j][1] > 13 || L[i][j][2] > 14 {
				valid = false

			}
		}
		if valid {
			s += (i + 1)
		}
	}
	fmt.Println(s)
}
func partTwo() {
	L := parsing()
	s := 0
	for i := range L {
		maxiR := 0
		maxiG := 0
		maxiB := 0
		for j := range L[i] {
			if L[i][j][0] > maxiR {
				maxiR = L[i][j][0]
			}
			if L[i][j][1] > maxiG {
				maxiG = L[i][j][1]
			}
			if L[i][j][2] > maxiB {
				maxiB = L[i][j][2]
			}
		}
		s += maxiR * maxiG * maxiB
	}
	fmt.Println(s)
}

//Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green
