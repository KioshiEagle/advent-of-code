package main

import (
	_ "embed"
	"fmt"
	"os"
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

type Pos struct{ X, Y int }
type Grid map[Pos]uint8
type State struct {
	pos Pos
	dir int
}

const (
	RIGHT = 0
	UP    = 1
	LEFT  = 2
	DOWN  = 3
)

var linest = strings.Split(inputDay, "\n")
var lines = linest[:len(linest)-1] //Problème avec la dernière ligne qui est vide
func parsing() Grid {
	var grid = make(Grid)
	for y := range lines {
		for x := range lines[0] {
			grid[Pos{X: x, Y: y}] = lines[y][x]
		}
	}
	return grid
}

var grid = parsing()

func nextState(s State) []State {
	dir := s.dir
	c := grid[Pos{X: s.pos.X, Y: s.pos.Y}]
	if dir == UP {
		if c == '.' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			return []State{n}
		}
		if c == '-' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			n2 := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n, n2}
		}
		if c == '|' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			return []State{n}
		}
		if c == '/' {
			n := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n}
		}
		if c == '\\' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			return []State{n}
		}
	}
	if dir == RIGHT {
		if c == '.' {
			n := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n}
		}
		if c == '-' {
			n := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n}
		}
		if c == '|' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			n2 := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n, n2}
		}
		if c == '/' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			return []State{n}
		}
		if c == '\\' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n}
		}
	}
	if dir == LEFT {
		if c == '.' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			return []State{n}
		}
		if c == '-' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			return []State{n}
		}
		if c == '|' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			n2 := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n, n2}
		}
		if c == '/' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n}
		}
		if c == '\\' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y - 1}, UP}
			return []State{n}
		}
	}
	if dir == DOWN {
		if c == '.' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n}
		}
		if c == '-' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			n2 := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n, n2}
		}
		if c == '|' {
			n := State{Pos{X: s.pos.X, Y: s.pos.Y + 1}, DOWN}
			return []State{n}
		}
		if c == '/' {
			n := State{Pos{X: s.pos.X - 1, Y: s.pos.Y}, LEFT}
			return []State{n}
		}
		if c == '\\' {
			n := State{Pos{X: s.pos.X + 1, Y: s.pos.Y}, RIGHT}
			return []State{n}
		}
	}
	fmt.Fprintln(os.Stderr, "nextState : case inattendue", s, string(c))
	return []State{}
}
func solve(s State) int {
	type Visited map[State]bool
	var visited = make(Visited)
	type Energized map[Pos]bool
	var energized = make(Energized)
	var todo []State
	todo = append(todo, s)
	for len(todo) > 0 {
		var s = todo[0]
		todo = todo[1:]
		if visited[s] || s.pos.X < 0 || s.pos.Y < 0 || s.pos.X >= len(lines[0]) || s.pos.Y >= len(lines) {
			continue
		}
		visited[s] = true
		energized[s.pos] = true
		var next = nextState(s)
		todo = append(todo, next...)
	}
	return len(energized)
}
func partOne() {
	var count = solve(State{Pos{X: 0, Y: 0}, RIGHT})
	fmt.Println(count)

}

func partTwo() {
	var maxi = 0
	for y := range lines {
		maxi = max(maxi, solve(State{Pos{X: 0, Y: y}, RIGHT}))
		maxi = max(maxi, solve(State{Pos{X: len(lines[0]), Y: y}, LEFT}))
	}
	for x := range lines[0] {
		maxi = max(maxi, solve(State{Pos{X: x, Y: 0}, DOWN}))
		maxi = max(maxi, solve(State{Pos{X: x, Y: len(lines)}, UP}))
	}
	fmt.Println(maxi)

}

/*
.|...\....
|.-.\.....
.....|-...
........|.
..........
.........\
..../.\\..
.-.-/..|..
.|....-|.\
..//.|....*/
