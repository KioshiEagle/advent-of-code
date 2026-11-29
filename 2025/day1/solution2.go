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

func parsing() []int {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	var L []int
	for _, v := range lines {
		if len(v) < 2 {
			continue
		}
		value, _ := strconv.Atoi(v[1:])
		if v[0] == 'R' {
			L = append(L, value)
		} else {
			L = append(L, -value)
		}
	}
	return L
}

func nextPos(s int, v int) int {
	s += v
	for s >= 100 {
		s -= 100
	}
	for s < 0 {
		s += 100
	}
	return s
}

func partOne() {
	L := parsing()
	s := 50
	numberZero := 0
	for _, v := range L {
		s = nextPos(s, v)
		if s == 0 {
			numberZero += 1
		}
	}
	fmt.Println(numberZero)
}

func partTwo() {
	L := parsing()
	s := 50
	numberZero := 0

	for _, v_full := range L {

		v_distance := abs(v_full)
		dial := s
		v_rem := v_distance

		if v_distance >= 100 {
			var n = v_distance / 100
			numberZero += n
			v_rem = v_distance % 100
		}

		if v_full < 0 {
			v_rem = -v_rem
		}

		if dial != 0 && (dial+v_rem <= 0 || dial+v_rem >= 100) {
			numberZero += 1
		}

		s = nextPos(s, v_full)
	}
	fmt.Println(numberZero)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
