package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var inputDay string
var memoire map[string]int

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

func parsing() map[string][]string {
	lines := strings.Split(strings.TrimSpace(inputDay), "\n")
	var dico = make(map[string][]string)
	for _, line := range lines {
		T := strings.Split(line, ":")
		key := T[0]
		T = strings.Split(strings.TrimSpace(T[1]), " ")
		dico[key] = T
	}
	return dico
}

func partOne() {
	dico := parsing()
	total := compter("you", "out", dico)
	fmt.Println(total)
}
func partTwo() {
	dico := parsing()
	// Obliger de couper car sinon explosion de mémoire
	// SCENARIO 1 : svr -> dac -> fft -> out
	memoire = make(map[string]int)
	s1_etape1 := compterMemoise("svr", "dac", dico)
	memoire = make(map[string]int)
	s1_etape2 := compterMemoise("dac", "fft", dico)
	memoire = make(map[string]int)
	s1_etape3 := compterMemoise("fft", "out", dico)

	total_scenario1 := s1_etape1 * s1_etape2 * s1_etape3

	// SCENARIO 2 : svr -> fft -> dac -> out
	memoire = make(map[string]int)
	s2_etape1 := compterMemoise("svr", "fft", dico)
	memoire = make(map[string]int)
	s2_etape2 := compterMemoise("fft", "dac", dico)
	memoire = make(map[string]int)
	s2_etape3 := compterMemoise("dac", "out", dico)

	total_scenario2 := s2_etape1 * s2_etape2 * s2_etape3

	fmt.Println(total_scenario1 + total_scenario2)
}

func compter(depart string, fin string, dico map[string][]string) int {
	var cheminsPossibles []string
	cheminsPossibles = append(cheminsPossibles, depart)
	var goodChemins = 0
	for {
		if len(cheminsPossibles) == 0 {
			break
		}
		chemin := cheminsPossibles[0]
		for _, suivant := range dico[chemin] {
			if suivant == fin {
				goodChemins += 1
			} else {
				cheminsPossibles = append(cheminsPossibles, suivant)
			}
		}
		if len(cheminsPossibles) != 0 {
			cheminsPossibles = cheminsPossibles[1:]
		} else {
			cheminsPossibles = []string{}
		}
	}
	return goodChemins

}

func compterMemoise(actuel string, fin string, dico map[string][]string) int {
	if actuel == fin {
		return 1
	}

	if val, existe := memoire[actuel]; existe {
		return val
	}

	total := 0
	voisins, ok := dico[actuel]
	if ok {
		for _, voisin := range voisins {
			total += compterMemoise(voisin, fin, dico)
		}
	}
	memoire[actuel] = total

	return total
}
