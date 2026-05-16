package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}
	var b [9][9]byte
	for i, s := range os.Args[1:] {
		if len(s) != 9 {
			fmt.Println("Error")
			return
		}
		copy(b[i][:], s)
	}
	if !solve(&b, 0) {
		fmt.Println("Error")
		return
	}
	for _, r := range b {
		for j, n := range r {
			fmt.Printf("%c", n)
			if j < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

func solve(b *[9][9]byte, idx int) bool {
	if idx == 81 {
		return true
	}
	r, c := idx/9, idx%9
	if b[r][c] != '.' {
		return solve(b, idx+1)
	}
	for n := byte('1'); n <= '9'; n++ {
		if valid(b, r, c, n) {
			b[r][c] = n
			if solve(b, idx+1) {
				return true
			}
			b[r][c] = '.'
		}
	}
	return false
}

func valid(b *[9][9]byte, r, c int, n byte) bool {
	for i := 0; i < 9; i++ {
		if b[r][i] == n || b[i][c] == n || b[3*(r/3)+i/3][3*(c/3)+i%3] == n {
			return false
		}
	}
	return true
}
