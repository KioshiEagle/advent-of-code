package main

import (
	_ "embed"
	"fmt"
	"sort"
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

func parsing() ([][]int, []int) {
	part := strings.Split(strings.TrimSpace(inputDay), "\n\n")
	ranges := strings.Split(part[0], "\n")
	var L [][]int
	for _, rang := range ranges {
		Tstr := strings.Split(rang, "-")
		var Tint []int
		for _, nb := range Tstr {
			v, _ := strconv.Atoi(nb)
			Tint = append(Tint, v)
		}
		L = append(L, Tint)
	}
	ingredientsstr := strings.Split(part[1], "\n")
	var ingredientsint []int
	for _, nb := range ingredientsstr {
		v, _ := strconv.Atoi(nb)
		ingredientsint = append(ingredientsint, v)
	}
	return L, ingredientsint
}

func partOne() {
	L, ingredients := parsing()
	var Fresh = make(map[int]bool)
	nbFresh := 0
	for _, rang := range L {
		for _, ingredient := range ingredients {
			if rang[0] <= ingredient && ingredient <= rang[1] && !Fresh[ingredient] {
				nbFresh += 1
				Fresh[ingredient] = true
				continue
			}
		}
	}
	fmt.Println(len(Fresh))
}
func partTwo() {
	L, _ := parsing()
	/*var Fresh []int
	for _, rang := range L {
		for i := rang[0]; i <= rang[1]; i++ {
			if !slices.Contains(Fresh, i) {
				Fresh = append(Fresh, i)
			}
		}
	}
	*/
	/*var dico = make(map[int]int)
	for _, rang := range L {
		for i := rang[0]; i <= rang[1]; i++ {
			dico[i] = 1
		}
	}
	fmt.Println(len(dico))
	*/
	sort.Slice(L, func(i, j int) bool {
		return L[i][0] < L[j][0]
	})
	var rangeFusionnes [][]int
	rangeFusionnes = append(rangeFusionnes, L[0])
	for _, rang := range L[1:] {
		latest := rangeFusionnes[len(rangeFusionnes)-1]
		if rang[0] <= latest[1] {
			if rang[1] >= latest[1] {
				latest[1] = rang[1]
			}
		} else {
			rangeFusionnes = append(rangeFusionnes, rang)
		}
	}
	nbFresh := 0
	for _, rang := range rangeFusionnes {
		nbFresh += rang[1] + 1 - rang[0]
	}
	fmt.Println(nbFresh)
	//fmt.Println(rangeFusionnes)
}
