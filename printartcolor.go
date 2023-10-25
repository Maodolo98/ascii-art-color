package main

import (
	"fmt"
	"os"
	"strings"
)

func PrintTermColor(s string, tab map[rune][]string, col string, tes string) {

	var lines []string

	lines = strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")

	for _, line := range lines {
		{
			//Parcour chaque ligne d map avec comme taille max 8
			spc := false
			//Parcourir chaque ligne du caractère

			for _, x := range line {
				if x < ' ' || x > '~' {
					spc = true
				}

			}
			if spc {
				fmt.Println("Presence d'un caractere non supporté")
				os.Exit(0)
			}

			for j := 0; j < 8; j++ {
				//Parcourir chaque ligne du caractère
				
				for _, x := range line {
					if strings.ContainsRune(tes, x) {
						fmt.Print(Color(col), tab[x][j])
					} else {
						fmt.Print("\u001b[38;2;255;255;255m" +tab[x][j])
					}
					// for _, ch := range tes {
					// 	// fmt.Println(string(x),string(ch))
					// 	if ch == x {
					// 		fmt.Print(Color(col), tab[x][j])
					// 		break
					// 	}
					// 	// else {
					// 	// 	fmt.Print("\u001b[38;2;255;255;255m"+tab[x][j])
					// 	// 	break
					// 	// }
					// }

				}
				fmt.Println()

			}

		}
	}
}
func PrintTermColore(s string, tab map[rune][]string, col string) {
	var lines []string
	lines = strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")
	for _, line := range lines {
		{
			//Parcour chaque ligne d map avec comme taille max 8
			spc := false
			//Parcourir chaque ligne du caractère
			for _, x := range line {
				if x < ' ' || x > '~' {
					spc = true
				}
			}
			if spc {
				fmt.Println("Presence d'un caractere non supporté")
				os.Exit(0)
			}
			for j := 0; j < 8; j++ {
				//Parcourir chaque ligne du caractère
				for _, x := range line {
					fmt.Print(Color(col),tab[x][j])
				}
				fmt.Println()
			}
		}
	}
}
