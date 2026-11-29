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
	//fmt.Println("--- Jour Partie 2---")
	//start := time.Now()
	partTwo()
	//fmt.Println(time.Since(start))
	//fmt.Println("--- Jour Partie 1---")
	//start = time.Now()
	partOne()
	//fmt.Println(time.Since(start))
}

func parsing() [][]int {
	lines := strings.Split(strings.TrimSpace((inputDay)), "\n")
	var L [][]int
	for _, line := range lines {
		T := strings.Split(line, "")
		var T2 []int
		for _, c := range T {
			v, _ := strconv.Atoi(c)
			T2 = append(T2, v)
		}
		L = append(L, T2)
	}
	return L
}
func pow10(n int) int {
	p := 1
	for i := 0; i < n; i++ {
		p *= 10
	}
	return p
}
func partOne() {
	L := parsing()
	ans := 0
	for _, bank := range L {
		idmax := 0
		maxi := 0
		for i, v := range bank[:len(bank)-1] {
			if v > maxi {
				idmax = i
				maxi = v
			}
		}
		maxi2 := 0
		for _, v := range bank[idmax+1:] {
			if v > maxi2 {
				maxi2 = v
			}
		}
		ans += maxi*10 + maxi2
	}
	fmt.Println(ans)
}
func partTwo() {
	L := parsing()
	ans := 0
	for _, bank := range L {
		lastindex := 0
		bankvoltage := 0
		for i := 0; i < 12; i++ {
			idmax := 0
			maxi := -1
			for j := lastindex; j <= len(bank)-12+i; j++ {
				if bank[j] > maxi {
					idmax = j
					maxi = bank[j]
				}
			}
			lastindex = idmax + 1
			bankvoltage += maxi * pow10(11-i)
		}
		ans += bankvoltage
	}
	fmt.Println(ans)
}
