package outils

import (
	"fmt"
	"os"

	"strings"
)

func PrintArt(s string, tab map[rune][]string, sortie string) {
	var file *os.File
	var error error
	path := "./output/" + sortie
	if sortie == "" {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		return
	} else {
		file, error = os.Create(path)
		if error != nil {
			fmt.Println("usage :go run . [OPTION] [STRING]")
			fmt.Println()
			fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
			return
		}

	}

	var lines []string

	if s == "\\n" {
		fmt.Print("\n")
		os.Exit(0)
	}

	if s != "" {
		lines = strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")
	} else {
		fmt.Print(s)
		os.Exit(0)
	}

	for i, line := range lines {
		//verify if line is vide
		if len(line) < 1 {
			if i != len(lines)-1 {
				fmt.Fprintln(file)
			} else {
				fmt.Fprintln(file)
				return
			}
			continue
		} else {
			//Parcour chaque ligne d map avec comme taille max 8
			for i := 0; i < 8; i++ {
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
				for _, x := range line {
					fmt.Fprint(file, tab[x][i])
				}
				fmt.Fprintln(file)

			}
		}
	}
	fmt.Fprintln(file)
}
