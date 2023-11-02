package outils

import (
	"fmt"
	"os"
	"strings"
	//"strings"
)

func Read(file string) (map[rune][]string, error) {
	var test bool = false
	ch := []string{"./baner/standard.txt", "./baner/shadow.txt", "./baner/thinkertoy.txt"}

	for _, x := range ch {
		if file == x {
			test = true
			break
		}
	}

	if !test {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		os.Exit(0)
	}


	input, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("Erreur de lecture %v", err)
	}

	tab := map[rune][]string{}

	rep := strings.ReplaceAll(string(input), "\r", "")
	div := strings.Split(rep, "\n")

	key := ' '
	lignes := []string{}

	for i, ligne := range div {
		if i==0{
			continue
		}

		if i%9 == 0 {
			lignes = append(lignes, ligne)
			tab[key] = lignes
			key++
			lignes = nil
		}
		if ligne != "" {
			lignes = append(lignes, ligne)
		}
	}
	return tab, nil
}