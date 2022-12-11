package main

import (
	"fmt"
	"os"
)

var tabSudoku = [9][9]int{}

func main() {
	// Permet de transformer l'argument en un tableau de int pour tabSudoku
	tab := os.Args[1:]
	x := 0
	for _, ligne := range tab {
		for i := 0; i < len(ligne); i++ {
			if ligne[i] == '.' {
				tabSudoku[x][i] = 0
			} else {
				tabSudoku[x][i] = int(ligne[i] - '0')
			}
		}
		x++
	}
	//
	if solution(0, 0) {
		affiche()
	} else {
		fmt.Println("Error")
	}
}

// elle parcourt le tabSudoku à partir de x,y en verifiant les occurances et en utilisant le backtracking
func solution(x int, y int) bool {

	if y == 9 { // Toutes les cellules sont résolues
		return true
	}
	if tabSudoku[y][x] != 0 {
		return solution(next(x, y))
	} else {
		for i := range [9]int{} {
			var v = i + 1
			if canPut(x, y, v) {
				tabSudoku[y][x] = v
				if solution(next(x, y)) {
					return true
				}
				tabSudoku[y][x] = 0
			}
		}
		return false
	}
}

// Elle permet de passer à la cellule suivante
func next(x int, y int) (int, int) {
	nextX, nextY := (x+1)%9, y
	if nextX == 0 {
		nextY = y + 1
	}
	return nextX, nextY
}

// la fonction verifie la possiblité de mettre une valeur dans une cellule du tableau
func canPut(x int, y int, value int) bool {
	return !isInvertical(x, y, value) &&
		!isInhorizontal(x, y, value) &&
		!isInblock(x, y, value)
}

// la fonction verifie si la valeur existe deja dans la colonne
func isInvertical(x int, y int, value int) bool {
	for i := range [9]int{} {
		if tabSudoku[i][x] == value {
			return true
		}
	}
	return false
}

// la fonction verifie si la valeur existe deja dans la ligne
func isInhorizontal(x int, y int, value int) bool {
	for i := range [9]int{} {
		if tabSudoku[y][i] == value {
			return true
		}
	}
	return false
}

// la fonction verifie si la valeur existe deja dans le block 3*3
func isInblock(x int, y int, value int) bool {
	sx, sy := int(x/3)*3, int(y/3)*3
	for dy := range [3]int{} {
		for dx := range [3]int{} {
			if tabSudoku[sy+dy][sx+dx] == value {
				return true
			}
		}
	}
	return false
}

// la fonction permet d'afficher le tableau

func affiche() {
	l := 0
	fmt.Println("------|-----|-----|")
	for _, row := range tabSudoku {
		fmt.Println(row)
		if l == 2 || l == 5 || l == 8 {
			fmt.Println("|-----|-----|-----|")
		}
		l++
	}
	fmt.Println()
}
