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
	//fmt.Println("--- Jour Partie 2---")
	//start := time.Now()
	parsingPartTwo()
	//fmt.Println(time.Since(start))
	//fmt.Println("--- Jour Partie 1---")
	//start = time.Now()
	partOne()
	//fmt.Println(time.Since(start))
}

func parsing() [][]string {
	columns := strings.Split(strings.TrimSpace(inputDay), "\n")
	var L [][]string
	for _, column := range columns {
		T := strings.Fields(column)
		L = append(L, T)
	}
	var L2 [][]string
	for i := range L[0] {
		var T []string
		for j := range L {
			T = append(T, L[j][i])
		}
		L2 = append(L2, T)
	}
	return L2
}

func partOne() {
	L := parsing()
	grandTotal := 0
	for _, column := range L {
		subTotal := 0
		if column[len(column)-1] == "*" {
			subTotal += 1
			for _, v := range column[:len(column)-1] {
				v, _ := strconv.Atoi(v)
				subTotal *= v
			}
		} else {
			for _, v := range column[:len(column)-1] {
				v, _ := strconv.Atoi(v)
				subTotal += v
			}
		}
		grandTotal += subTotal
	}
	fmt.Println(grandTotal)
}
func parsingPartTwo() {
	lines := strings.Split(inputDay, "\n")
	lines = lines[:len(lines)-1]
	var operators = strings.Fields(lines[len(lines)-1])
	lines = lines[:len(lines)-1]
	var indexSeparation []int
	for i := range lines[0] {
		allspace := true
		for _, line := range lines {
			if line[i] != ' ' {
				allspace = false
			}
		}
		if allspace {
			indexSeparation = append(indexSeparation, i)
		}
	}
	ans := 0
	temp := 0
	colonne := 0
	if operators[colonne] == "*" {
		temp = 1
	} else {
		temp = 0
	}
	for i := range lines[0] {
		nbstr := ""
		if slices.Contains(indexSeparation, i) {
			colonne += 1
			ans += temp
			if operators[colonne] == "*" {
				temp = 1
			} else {
				temp = 0
			}
			continue
		}
		for _, line := range lines {
			nbstr += string(line[i])

		}
		nb, _ := strconv.Atoi(strings.TrimSpace(nbstr))
		if operators[colonne] == "*" {
			temp *= nb
		} else {
			temp += nb
		}
	}
	ans += temp
	fmt.Println(ans)
}

/*func partTwo() {
	L := parsing()
	grandTotal := 0
	for _, column := range L {
		maxiTaille := 0
		n := len(column) - 1
		operator := column[n]
		column = column[:n]
		for _, vstr := range column {
			if len(vstr) > maxiTaille {
				maxiTaille = len(vstr)
			}
		}
		subTotal := 0
		if operator == "*" {
			subTotal += 1
			for j := 0; j < maxiTaille; j++ {
				cstr := ""
				for _, vstr := range column {
					m := len(vstr)
					if m-j <= 0 {
						continue
					}
					cstr += string(vstr[m-j-1])
				}
				c, _ := strconv.Atoi(cstr)
				subTotal *= c
			}
		} else {
			for j := 0; j < maxiTaille; j++ {
				cstr := ""
				for _, vstr := range column {
					m := len(vstr)
					if m-j <= 0 {
						continue
					}
					cstr += string(vstr[m-j-1])
				}
				c, _ := strconv.Atoi(cstr)
				subTotal += c
			}
		}
		grandTotal += subTotal
	}
	fmt.Println(grandTotal)

}
*/
