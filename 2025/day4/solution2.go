package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string

func main() {
	//fmt.Println("--- Jour Partie 2---")
	//start := time.Now()
	partTwo()
	//fmt.Println(time.Since(start))
	//fmt.Println("--- Jour Partie 1---")
	//start = time.Now()
	partOne()
	//fmt.Println(time.Since(start))
}

type Pos struct{ X, Y int }
type Grid map[Pos]int

var grid = make(Grid)

func parsing() Grid {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '@' {
				grid[Pos{X: j, Y: i}] = 1
			}
		}
	}
	return grid
}

func partOne() {
	dico := parsing()
	ans := 0
	for key := range dico {
		x := key.X
		y := key.Y
		nbVoisins := 0
		nbVoisins += dico[Pos{X: x + 1, Y: y}] + dico[Pos{X: x + 1, Y: y + 1}] + dico[Pos{X: x - 1, Y: y}] + dico[Pos{X: x + 1, Y: y - 1}] + dico[Pos{X: x - 1, Y: y - 1}] + dico[Pos{X: x, Y: y - 1}] + dico[Pos{X: x, Y: y + 1}] + dico[Pos{X: x - 1, Y: y + 1}]
		if nbVoisins < 4 {
			ans += 1
		}
	}
	fmt.Println(ans)
}
func partTwo() {
	dico := parsing()
	ans := 0
	for {
		notfind := true
		for key := range dico {
			x := key.X
			y := key.Y
			nbVoisins := 0
			nbVoisins += dico[Pos{X: x + 1, Y: y}] + dico[Pos{X: x + 1, Y: y + 1}] + dico[Pos{X: x - 1, Y: y}] + dico[Pos{X: x + 1, Y: y - 1}] + dico[Pos{X: x - 1, Y: y - 1}] + dico[Pos{X: x, Y: y - 1}] + dico[Pos{X: x, Y: y + 1}] + dico[Pos{X: x - 1, Y: y + 1}]
			if nbVoisins < 4 {
				ans += 1
				delete(dico, key)
				notfind = false
			}
		}
		if notfind {
			break
		}
	}
	fmt.Println(ans)
}
