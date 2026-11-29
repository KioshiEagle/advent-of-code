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

type Pos = struct{ X, Y int }

func parsing() []Pos {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	var L []Pos
	for _, line := range lines {
		T := strings.Split(line, ",")
		x, _ := strconv.Atoi(T[0])
		y, _ := strconv.Atoi(T[1])
		L = append(L, Pos{X: x, Y: y})
	}
	return L
}
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func partOne() {
	L := parsing()
	maxiArea := 0
	for i := range L {
		for j := i; j < len(L); j++ {
			long := abs(L[i].X-L[j].X) + 1
			larg := abs(L[i].Y-L[j].Y) + 1
			area := long * larg
			if area > maxiArea {
				maxiArea = area
			}
		}
	}
	fmt.Println(maxiArea)
}

/* Fonctionne mais très très très très long
func partTwo() {
	L := parsing()
	var delimitations = make(map[int][]int)
	L = append(L, L[0])
	for i := 0; i < len(L)-1; i++ {
		if L[i].X-L[i+1].X == 0 {
			x := L[i].X
			delimitations[x] = append(delimitations[x], L[i].Y, L[i+1].Y)
		} else {
			y := L[i].Y
			if L[i].X >= L[i+1].X {
				for x := L[i+1].X; x <= L[i].X; x++ {
					delimitations[x] = append(delimitations[x], y)
				}
			} else {
				for x := L[i].X; x <= L[i+1].X; x++ {
					delimitations[x] = append(delimitations[x], y)
				}
			}
		}
	}
	var goodZone = make(map[Pos]bool)
	for x := range delimitations {
		Ly := delimitations[x]
		ymin := slices.Min(Ly)
		ymax := slices.Max(Ly)
		fmt.Println(ymax - ymin)
		for y := ymin; y <= ymax; y++ {
			goodZone[Pos{X: x, Y: y}] = true
		}
	}
	maxiArea := 0
	for i := range L {
		for j := i; j < len(L); j++ {
			xmin := 0
			xmax := 0
			if L[i].X-L[j].X >= 0 {
				xmin = L[j].X
				xmax = L[i].X
			} else {
				xmax = L[j].X
				xmin = L[i].X
			}
			ymin := 0
			ymax := 0
			if L[i].Y-L[j].Y >= 0 {
				ymin = L[j].Y
				ymax = L[i].Y
			} else {
				ymax = L[j].Y
				ymin = L[i].Y
			}
			good := true
			for x := xmin; x <= xmax; x++ {
				for y := ymin; y <= ymax; y++ {
					_, b := goodZone[Pos{X: x, Y: y}]
					if !b {
						good = false
					}
				}
			}
			if !good {
				continue
			}
			long := abs(L[i].X-L[j].X) + 1
			larg := abs(L[i].Y-L[j].Y) + 1
			area := long * larg
			if area > maxiArea {
				maxiArea = area
			}
		}
	}
	fmt.Println(maxiArea)
}

*/

func partTwo() {
	L := parsing()
	n := len(L)
	var border = make(map[Pos]int)
	L = append(L, L[0])
	for i := 0; i < n-1; i++ {
		if L[i].X-L[i+1].X == 0 {
			x := L[i].X
			if L[i].Y >= L[i+1].Y {
				// On va vers le haut
				for y := L[i+1].Y; y <= L[i].Y; y++ {
					border[Pos{X: x + 1, Y: y}] = 1 // On prend la colonne à gauche
				}
			} else {
				// On va vers le bas
				for y := L[i+1].Y; y <= L[i].Y; y++ {
					border[Pos{X: x - 1, Y: y}] = 1 // On prend la colonne à droite
				}
			}
		} else {
			y := L[i].Y
			if L[i].X >= L[i+1].X {
				// On va vers la gauche
				for x := L[i+1].X; x <= L[i].X; x++ {
					border[Pos{X: x, Y: y + 1}] = 1 // On prend la colonne en dessous
				}
			} else {
				for x := L[i].X; x <= L[i+1].X; x++ {
					border[Pos{X: x, Y: y - 1}] = 1 // On prend la colonne au dessus
				}
			}
		}
	}
	maxiArea := 0
	for i := range L {
		for j := i; j < n; j++ {
			xmin := 0
			xmax := 0
			if L[i].X-L[j].X >= 0 {
				xmin = L[j].X
				xmax = L[i].X
			} else {
				xmax = L[j].X
				xmin = L[i].X
			}
			ymin := 0
			ymax := 0
			if L[i].Y-L[j].Y >= 0 {
				ymin = L[j].Y
				ymax = L[i].Y
			} else {
				ymax = L[j].Y
				ymin = L[i].Y
			}
			// Verification a rajouter

			//
			long := xmax - xmin + 1
			larg := ymax - ymin + 1
			area := long * larg
			if area > maxiArea {
				maxiArea = area
			}
		}
	}
	fmt.Println(maxiArea)
}

//Test
