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

func parsing() [][][]int {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	var L [][][]int
	for _, line := range lines {
		T := strings.Split(line, " ")
		var T2 [][]int
		var goal []int
		for _, c := range T[0][1 : len(T[0])-1] {
			if c == '.' {
				goal = append(goal, 0)
			} else {
				goal = append(goal, 1)
			}
		}
		T2 = append(T2, goal)
		for _, bouton_lumieres := range T[1 : len(T)-1] {
			lum := strings.Split(strings.Trim(bouton_lumieres, "()"), ",")
			var lumT []int
			for _, l := range lum {
				lint, _ := strconv.Atoi(l)
				lumT = append(lumT, lint)
			}
			T2 = append(T2, lumT)
		}
		L = append(L, T2)
	}
	return L
}

func partOne() {
	L := parsing()
	total := 0
	for _, machine := range L {
		goal := machine[0]
		boutons := machine[1:]
		nb_boutons := len(boutons)
		nb_lumieres := len(goal)
		min_coups := 100000
		trouve := false
		total_combinaisons := 1
		for k := 0; k < nb_boutons; k++ {
			total_combinaisons = total_combinaisons * 2
		}
		for i := 0; i < total_combinaisons; i++ {

			etat := make([]int, nb_lumieres)
			nb_appuis_test := 0

			for j := 0; j < nb_boutons; j++ {

				puissance_deux := 1
				for p := 0; p < j; p++ {
					puissance_deux = puissance_deux * 2
				}
				if (i/puissance_deux)%2 == 1 {
					nb_appuis_test++

					for _, lampe := range boutons[j] {
						if etat[lampe] == 0 {
							etat[lampe] = 1
						} else {
							etat[lampe] = 0
						}
					}
				}
			}

			match := true
			for k := 0; k < nb_lumieres; k++ {
				if etat[k] != goal[k] {
					match = false
					break
				}
			}

			if match {
				trouve = true
				if nb_appuis_test < min_coups {
					min_coups = nb_appuis_test
				}
			}
		}

		if trouve {
			total += min_coups
		}
	}

	fmt.Println(total)
}
func partTwo() {
	fmt.Println("placeholder2")

}
