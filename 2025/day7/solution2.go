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

type Pos = struct{ X, Y int }
type Grid = map[Pos]int

var grid = make(Grid)

func parsing() (Grid, Pos, int, int) {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	var source Pos
	n := len(lines)
	m := len(lines[0])
	for i := range lines {
		for j := range lines[0] {
			var pos = Pos{X: j, Y: i}
			if lines[i][j] == '^' {
				grid[pos] = 1
			} else {
				grid[pos] = 0
			}
			if lines[i][j] == 'S' {
				source = pos
			}
		}
	}
	return grid, source, n, m
}

func partOne() {
	grid, source, n, _ := parsing()
	var chemins []Pos
	chemins = append(chemins, source)
	ans := 0
	for i := 0; i < len(chemins); i++ {
		chemin := chemins[i]
		x := chemin.X
		y := chemin.Y
		if y >= n || grid[chemin] == -1 {
			continue
		}
		if grid[chemin] == 1 {
			ans += 1
			grid[chemin] = -1
			gauche := Pos{X: x - 1, Y: y + 1}
			droite := Pos{X: x + 1, Y: y + 1}
			chemins = append(chemins, gauche, droite)
		} else {
			suivant := Pos{X: x, Y: y + 1}
			chemins = append(chemins, suivant)
		}
	}
	fmt.Println(ans)
}
func partTwo() {
	grid, source, n, m := parsing()
	var gridnbchemins = make(map[Pos]int)
	for y := 0; y <= n; y++ {
		var temp []int
		for x := 0; x < m; x++ {
			pos := Pos{X: x, Y: n - y}
			if y == 0 {
				gridnbchemins[pos] = 1
				continue
			}
			gridnbchemins[pos] = gridnbchemins[Pos{X: x, Y: n - y + 1}]
			if grid[pos] == 1 {
				temp = append(temp, x)

			}
		}
		for _, x := range temp {
			pos := Pos{X: x, Y: n - y}
			gridnbchemins[pos] = gridnbchemins[Pos{X: x - 1, Y: n - y}] + gridnbchemins[Pos{X: x + 1, Y: n - y}]
		}
	}
	fmt.Println(gridnbchemins[source])
}
