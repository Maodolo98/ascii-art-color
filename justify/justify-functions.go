package justify

import (
	"bufio"
	"fmt"
	"ascii-art-color/Errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Determine size of commande line
func Termsize() int {
	size := 0
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		fmt.Println("Command line size not mmatched")
		os.Exit(0)
	}
	tabout := strings.Fields(string(out))
	if len(tabout) == 2 {
		strsize := tabout[1]
		size, _ = strconv.Atoi(strsize)
	}
	return size
}

// return a slice of strings composed by element of an ascci art representation of a string
func asciiart(s, banner string, justified bool) []string {
	file, _ := os.Open(banner)
	text := bufio.NewScanner(file)
	tab := []string{}
	for text.Scan() {
		tab = append(tab, text.Text())
	}
	//THis one allows us to keep on a tab the elements written on the terminal
	tab1 := []string{}
	if !justified {
		//Here for each element "s[k]" given this double boucle allows us to keep them on the tab
		for k := 0; k < len(s); k++ {
			for i := 0; i < len(tab); i++ {
				if i >= (int(s[k]-32)*9)+1 && i <= (int(s[k]-32)*9)+8 {
					tab1 = append(tab1, tab[i])
				}
			}
		}
	} else {
		count := 0
		for k := 0; k < len(s); k++ {
			if s[k] != ' ' {
				for i := 0; i < len(tab); i++ {
					if i >= (int(s[k]-32)*9)+1 && i <= (int(s[k]-32)*9)+8 {
						tab1 = append(tab1, tab[i])
					}
				}
			} else {
				if count != 0 {
					for i := 0; i < 8; i++ {
						tab1 = append(tab1, handlespace("justify", s, banner))
					}
				} else {
					for i := 0; i < 8; i++ {
						tab1 = append(tab1, fillempty(s, banner))
					}
				}
				count++
			}
		}
	}
	return tab1
}

// return a lenght of a line of a word's ascii art representation
func lenofword(tab []string) int {
	long := 0
	for j := 0; j < len(tab); j += 8 {
		long += len(tab[j])
	}
	return long
}

// return a lenght of a line of a string's ascii art representation when string 's justified
func lenofjustword(s, banner string) int {
	long := 0
	tab := strings.Split(s, " ")
	for _, str := range tab {
		asciitab := asciiart(str, banner, false)
		long += lenofword(asciitab)
	}
	return long
}

// This function return a string made by space
func fillempty(text, banner string) string {
	space := Termsize() - lenofjustword(text, banner)
	Errors.TextSize(space)
	tab := strings.Split(text, " ")
	space /= (len(tab) - 1)
	space += space % (len(tab) - 1)
	enter := ""
	for i := 0; i < space; i++ {
		enter += " "
	}
	return enter
}
func handlespace(align, text, banner string) string {
	enter := ""
	if align != "justify" {
		space := Termsize() - lenofword(asciiart(text, banner, false))
		Errors.TextSize(space)
		if align == "center" {
			space /= 2
		}
		for i := 0; i < space; i++ {
			enter += " "
		}
	}
	if align == "justify" {
		space := Termsize() - lenofjustword(text, banner)
		Errors.TextSize(space)
		tab := strings.Split(text, " ")
		space /= len(tab) - 1
		for i := 0; i < space; i++ {
			enter += " "
		}
	}
	return enter
}
func left(s, banner string) {
	tab := asciiart(s, banner, false)
	for l := 0; l < 8; l++ {
		for i := l; i < len(tab); i += 8 {
			fmt.Print(tab[i])
		}
		fmt.Print(handlespace("left", s, banner))
		fmt.Print("\n")
	}
}
func right(s, banner string) {
	tab := asciiart(s, banner, false)
	for l := 0; l < 8; l++ {
		fmt.Print(handlespace("right", s, banner))
		for i := l; i < len(tab); i += 8 {
			fmt.Print(tab[i])
		}
		fmt.Print("\n")
	}
}
func center(s, banner string) {
	tab := asciiart(s, banner, false)
	for l := 0; l < 8; l++ {
		fmt.Print(handlespace("center", s, banner))
		for i := l; i < len(tab); i += 8 {
			fmt.Print(tab[i])
		}
		fmt.Print(handlespace("center", s, banner))
		if Termsize()-lenofword(asciiart(s, banner, false))%2 != 0 {
			fmt.Print(" ")
		}
		fmt.Print("\n")
	}
}
func justify(s, banner string) {
	wordtab := strings.Fields(s)
	if len(wordtab) == 1 {
		left(s, banner)
		return
	}
	tab := asciiart(s, banner, true)
	for l := 0; l < 8; l++ {
		for i := l; i < len(tab); i += 8 {
			fmt.Print(tab[i])
		}
		fmt.Print("\n")
	}
}
