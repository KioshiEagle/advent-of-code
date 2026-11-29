package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputDay string

func main() {
	var lines = strings.Split(inputDay, "\n")
	var L1 []int
	var L2 []int
	for _, v := range lines[:len(lines)-1] {
		var a = strings.Split(v, "   ")
		var int1, _ = strconv.Atoi(a[0])
		var int2, _ = strconv.Atoi(a[1])
		L1 = append(L1, int1)
		L2 = append(L2, int2)
	}
	slices.Sort(L1)
	slices.Sort(L2)
	var s int
	for i := range L1 {
		var ans = L1[i] - L2[i]
		if ans >= 0 {
			s += ans
		} else {
			s -= ans
		}
	}

	//Partie 2 :
	dico := make(map[int]int)
	for _, v := range L2 {
		dico[v] += 1
	}
	var soluce int
	for _, v := range L1 {
		soluce += v * dico[v]
	}
	fmt.Println(soluce)
	fmt.Println(s)
}
