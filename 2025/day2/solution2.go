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
	lines := strings.Split(strings.TrimSpace(inputDay), ",")
	var L [][]int
	for _, line := range lines {
		T := strings.Split(line, "-")
		deb, _ := strconv.Atoi(T[0])
		fin, _ := strconv.Atoi(T[1])
		var J = []int{deb, fin}
		L = append(L, J)

	}
	return L
}

func partOne() {
	L := parsing()
	var invalidId []int
	for _, rangeId := range L {
		for i := 0; i < rangeId[1]; i++ {
			n := strconv.Itoa(i)
			nnstr := n + n
			nnint, _ := strconv.Atoi(nnstr)
			if nnint > rangeId[1] {
				break
			}
			if nnint >= rangeId[0] {
				invalidId = append(invalidId, nnint)
			}
		}
	}
	ans := 0
	for _, id := range invalidId {
		ans += id
	}
	fmt.Println(ans)
}

/* Partie 2 de base (trop longue) environ 2 secondes

func partTwo() {
	L := parsing()
	var invalidId []int
	for _, rangeId := range L {
		for id := rangeId[0]; id <= rangeId[1]; id++ {
			idstr := strconv.Itoa(id)
			for nbdigit := 1; nbdigit < len(idstr); nbdigit++ {
				n := idstr[:nbdigit]
				for i := 0; i < len(idstr)+1; i++ {
					nnstr := strings.Repeat(n, i)
					nnint, _ := strconv.Atoi(nnstr)
					if nnint > rangeId[1] {
						break
					}
					if nnint == id && !slices.Contains(invalidId, nnint) {
						invalidId = append(invalidId, nnint)
					}
				}
			}
		}
	}
	ans := 0
	for _, id := range invalidId {
		ans += id
	}
	fmt.Println(ans)
*/

/*
Fonction censé être meilleure mais en fate bien pire environ 50 secondes

	func partTwo() {
		L := parsing()
		maxi := 0
		for _, rang := range L {
			if rang[1] > maxi {
				maxi = rang[1]
			}
		}
		maxistr := strconv.Itoa(maxi)
		n := len(maxistr)
		var dico = make(map[int]bool)
		for m := 1; m < maxi/2+1; m++ {
			for k := 2; k < n/2+1; k++ {
				mstr := strconv.Itoa(m)
				if len(mstr)*k > n {
					break
				}
				mmstr := strings.Repeat(mstr, k)
				mmint, _ := strconv.Atoi(mmstr)
				dico[mmint] = true
			}
		}
		fmt.Println(dico)
	}
*/
// En fait fallait échanger les deux boucles, 38 ms au lieu de 50 secondes !
func partTwo() {
	L := parsing()
	maxi := 0
	for _, rang := range L {
		if rang[1] > maxi {
			maxi = rang[1]
		}
	}
	maxistr := strconv.Itoa(maxi)
	n := len(maxistr)
	var dico = make(map[int]bool)
	for k := 2; k <= n; k++ {
		maxmstr := strings.Repeat("9", n/k)
		maxm, _ := strconv.Atoi(maxmstr)
		for m := 1; m <= maxm; m++ {
			mstr := strconv.Itoa(m)
			mmstr := strings.Repeat(mstr, k)
			mmint, _ := strconv.Atoi(mmstr)
			dico[mmint] = true
		}
	}
	ans := 0
	for _, rang := range L {
		for i := rang[0]; i <= rang[1]; i++ {
			if dico[i] {
				ans += i
				dico[i] = false
			}
		}
	}
	fmt.Println(ans)
}
