package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed inputtest.txt
var inputDay string

type Node struct {
	X, Y int
	W    byte
}
type WeightedMatrixAgency map[Node][]Node

func main() {
	fmt.Println("--- Jour Partie 2---")
	start := time.Now()
	partTwo()
	fmt.Println(time.Since(start))
	fmt.Println("--- Jour Partie 1---")
	start = time.Now()
	partOne()
	fmt.Println(time.Since(start))
}

func parsing() WeightedMatrixAgency {
	lines := strings.Split(inputDay, "\n")
	lines = lines[:len(lines)-1]
	var matrix = make(WeightedMatrixAgency)
	for y := range lines {
		for x := range lines[0] {
			current := Node{X: x, Y: y, W: lines[y][x]}
			var neighbours []Node
			if x < 0 {
				neighbours = append(neighbours, Node{X: x - 1, Y: y, W: lines[y][x-1]})
			}
			if x < len(lines[0])-1 {
				neighbours = append(neighbours, Node{X: x + 1, Y: y, W: lines[y][x+1]})
			}
			if y < 0 {
				neighbours = append(neighbours, Node{X: x, Y: y - 1, W: lines[y-1][x]})
			}
			if y < len(lines[0])-1 {
				neighbours = append(neighbours, Node{X: x, Y: y + 1, W: lines[y+1][x]})
			}
			matrix[current] = neighbours
		}
	}
	return matrix
}

func partOne() {
	m := parsing()
	//Disjkstra Algorithm
	fmt.Println(m)
	fmt.Println("placeholder1")
}
func partTwo() {
	fmt.Println("placeholder2")

}
