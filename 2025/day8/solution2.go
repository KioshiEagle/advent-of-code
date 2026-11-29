package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strconv"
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

type Pos = struct{ X, Y, Z int }

func parsing() []Pos {
	lines := strings.Fields(strings.TrimSpace(inputDay))
	var L []Pos
	for _, box := range lines {
		T := strings.Split(box, ",")
		x, _ := strconv.Atoi(T[0])
		y, _ := strconv.Atoi(T[1])
		z, _ := strconv.Atoi(T[2])
		L = append(L, Pos{X: x, Y: y, Z: z})
	}
	return L
}

type Couple = struct {
	p, q Pos
	d    float64
}

func partOne() {
	L := parsing()
	var circuits [][]Pos
	var distances []Couple
	for i, p := range L {
		for j := i + 1; j < len(L); j++ {
			q := L[j]
			d := math.Sqrt(float64((q.X-p.X)*(q.X-p.X) + (q.Y-p.Y)*(q.Y-p.Y) + (q.Z-p.Z)*(q.Z-p.Z)))
			distances = append(distances, Couple{p, q, d})
		}

	}
	slices.SortFunc(distances, func(a Couple, b Couple) int {
		if a.d < b.d {
			return -1
		}
		if a.d > b.d {
			return 1
		}
		return 0
	})
	for i := 0; i < 1000; i++ {
		couple := distances[i]
		p := couple.p
		q := couple.q
		circuitP := -1
		circuitQ := -1
		for i, circuit := range circuits {
			if slices.Contains(circuit, p) {
				circuitP = i
			}
			if slices.Contains(circuit, q) {
				circuitQ = i
			}
		}
		if circuitP == -1 {
			if circuitQ == -1 {
				T := []Pos{p, q}
				circuits = append(circuits, T)
			} else {
				circuits[circuitQ] = append(circuits[circuitQ], p)
			}
		} else {
			if circuitQ == -1 {
				circuits[circuitP] = append(circuits[circuitP], q)
			} else if circuitP == circuitQ {
				continue
			} else {
				circuits[circuitP] = append(circuits[circuitP], circuits[circuitQ]...)
				circuits = append(circuits[:circuitQ], circuits[circuitQ+1:]...)
			}
		}
	}
	slices.SortFunc(circuits, func(a []Pos, b []Pos) int {
		return len(b) - len(a)
	})
	ans := len(circuits[0]) * len(circuits[1]) * len(circuits[2])
	fmt.Println(ans)
}
func partTwo() {
	L := parsing()
	var circuits [][]Pos
	var distances []Couple
	for i, p := range L {
		for j := i + 1; j < len(L); j++ {
			q := L[j]
			d := math.Sqrt(float64((q.X-p.X)*(q.X-p.X) + (q.Y-p.Y)*(q.Y-p.Y) + (q.Z-p.Z)*(q.Z-p.Z)))
			distances = append(distances, Couple{p, q, d})
		}
	}
	slices.SortFunc(distances, func(a Couple, b Couple) int {
		if a.d < b.d {
			return -1
		}
		if a.d > b.d {
			return 1
		}
		return 0
	})
	nbBox := len(L)
	nbBoxVu := 0
	var lastCouple Couple
	for i := 0; i < len(distances); i++ {
		if len(circuits) == 1 && nbBoxVu == nbBox {
			break
		}
		couple := distances[i]
		lastCouple = couple
		p := couple.p
		q := couple.q
		circuitP := -1
		circuitQ := -1
		for i, circuit := range circuits {
			if slices.Contains(circuit, p) {
				circuitP = i
			}
			if slices.Contains(circuit, q) {
				circuitQ = i
			}
		}
		if circuitP == -1 && circuitQ == -1 {
			nbBoxVu += 2
		} else if circuitP == -1 || circuitQ == -1 {
			nbBoxVu += 1
		}
		if circuitP == -1 {
			if circuitQ == -1 {
				T := []Pos{p, q}
				circuits = append(circuits, T)
			} else {
				circuits[circuitQ] = append(circuits[circuitQ], p)
			}
		} else {
			if circuitQ == -1 {
				circuits[circuitP] = append(circuits[circuitP], q)
			} else if circuitP == circuitQ {
				continue
			} else {
				circuits[circuitP] = append(circuits[circuitP], circuits[circuitQ]...)
				circuits = append(circuits[:circuitQ], circuits[circuitQ+1:]...)
			}
		}
	}
	slices.SortFunc(circuits, func(a []Pos, b []Pos) int {
		return len(b) - len(a)
	})
	ans := lastCouple.p.X * lastCouple.q.X
	fmt.Println(ans)
}
