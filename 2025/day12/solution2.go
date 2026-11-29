package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed inputtest.txt
var inputDay string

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

func parsing() [][][]int {
	lines := strings.Split(strings.TrimSpace(inputDay), " \n")
	var L [][][]int
	for i := range lines {
		if len(lines[i]) == 2 {
			fmt.Println("test")
		}
	}
	return L
}

func partOne() {
	L := parsing()

	fmt.Println(L)
}
func partTwo() {
	fmt.Println("placeholder2")

}
