package outils

import (
	"fmt"
	"os"
)

func Alaligne(text string) {
	if len(text) == 0 {
		os.Exit(0)
	}

	var RuneText = []rune(text)

	var actif = false
	for i := 0; i < len(RuneText); i = i + 2 {
		if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
			actif = true
		} else {
			actif = false
			break
		}
		if i+1 == len(RuneText) {
			actif = true
			break
		}
	}
	if actif {
		for i := 0; i < len(RuneText); i++ {
			if i+1 == len(RuneText) {
				os.Exit(0)
			}
			if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
				fmt.Println()
			}
		}
	}
}
