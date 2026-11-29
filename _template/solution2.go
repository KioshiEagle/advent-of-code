// Squelette de départ pour un nouveau jour : copier ce fichier dans <année>/day<N>/,
// placer son propre input dans input.txt, puis lancer `go run .` depuis ce dossier.
package main

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed input.txt
var inputDay string

func main() {
	start := time.Now()
	partTwo()
	partOne()
	fmt.Println(time.Since(start))
}

func parsing() []string {
	return strings.Split(strings.TrimSpace(inputDay), "\n")
}

func partOne() {
	lines := parsing()
	fmt.Println(len(lines))
}

func partTwo() {
	lines := parsing()
	fmt.Println(len(lines))
}
