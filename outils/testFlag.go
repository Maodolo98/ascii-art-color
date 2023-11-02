package outils

import (
	"ascii-art-color/color"
	"fmt"
	"os"
	"strings"
)

func TestInput(args []string) {
	//flag := "--output"
	var file string
	var text string
	var sortie string
	var tes string
	if len(args) > 4 || len(args) == 0 {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		os.Exit(0)
	}
	if len(args) == 1 && !HasFlag(args[0]) {
		text = args[0]
		file = "standard"
		Alaligne(text)
		dict, err := Read("./baner/" + file + ".txt")
		if err != nil {
			fmt.Println(err.Error())
			return
		}

		PrintTerm(text, dict)
		os.Exit(0)
		//return
	}
	arg1 := args[0]

	if HasFlag(arg1) {
		sortie = RecupFile(arg1)
		//fmt.Println(sortie)

		if !VerifExtension(sortie, "txt") {
			fmt.Println("usage :go run . [OPTION] [STRING]")
			fmt.Println()
			fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
			os.Exit(0)
		} else {
			if len(args) > 3 || len(args) < 1 {
				fmt.Println("usage :go run . [OPTION] [STRING]")
				fmt.Println()
				fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
				return
			}

			if len(args) == 2 {
				text = args[1]
				file = "standard"
			}
			if len(args) == 3 {
				text = args[1]
				file = args[2]
			}
			Alaligne(text)
			dict, err := Read("./baner/" + file + ".txt")
			if err != nil {
				fmt.Println(err.Error())
				return
			}
			(PrintArt(text, dict, sortie))
			return

		}
	}
	if HasFlagcol(arg1) {
		sortie = RecupFileColor(arg1)
		//fmt.Println(sortie)
		if len(args) > 4 || len(args) < 1 {
			fmt.Println("usage :go run . [OPTION] [STRING]")
			fmt.Println()
			fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
			return
		}

		if len(args) == 2 {
			text = args[1]
			file = "standard"
			Alaligne(text)
			dict, err := Read("./baner/" + file + ".txt")
			if err != nil {
				fmt.Println(err.Error())
				return
			}
			(color.PrintTermColore(text, dict, sortie))
		}
		if len(args) == 3 {
			text = args[2]
			tes = args[1]
			if text != "standard" && text != "thinkertoy" && text != "shadow" {
				Alaligne(text)
				dict, _ := Read("./baner/standard.txt")
				(color.PrintTermColor(text, dict, sortie, tes))
			} else {
				Alaligne(tes)
				dict, err := Read("./baner/" + text + ".txt")
				if err != nil {
					fmt.Println(err.Error())
					return
				}
				(color.PrintTermColore(tes, dict, sortie))
			}

		}
		if len(args) == 4 {
			tes = args[1]
			text = args[2]
			file = args[3]
			Alaligne(text)
			dict, err := Read("./baner/" + file + ".txt")
			if err != nil {
				fmt.Println(err.Error())
				return
			}
			(color.PrintTermColor(text, dict, sortie, tes))
		}

	} else {
		var file, text string

		args := os.Args[1:]
		if len(args) > 2 {
			fmt.Println("usage :go run . [OPTION] [STRING]")
			fmt.Println()
			fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
			return
		}

		if len(args) < 1 {
			fmt.Println("usage :go run . [OPTION] [STRING]")
			fmt.Println()
			fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
			return
		}

		if len(args) == 1 {
			text = args[0]
			file = "standard"
		}
		if len(args) == 2 {
			text = args[0]
			file = args[1]
		}
		Alaligne(text)
		dict, err := Read("./baner/" + file + ".txt")
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		PrintTerm(text, dict)
	}

}

func HasFlag(s string) bool {
	if strings.HasPrefix(s, "--output=") {
		return true
	} else if (strings.HasPrefix(s, "--output=")) && len(os.Args) != 1 {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		os.Exit(0)
	}
	return false
}

func HasFlagcol(s string) bool {
	if strings.HasPrefix(s, "--color=") {
		return true
	} else if (strings.HasPrefix(s, "--color=")) && len(os.Args) != 1 {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		os.Exit(0)
	}
	return false
}

func RecupFile(arg1 string) string {
	file := ""
	for i := 9; i < len(arg1); i++ {
		file += string(arg1[i])
	}
	if file == ".txt" {
		fmt.Println("usage :go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --color=<color> <letters to be colored> 'something'")
		os.Exit(0)
	}
	return file
}
func RecupFileColor(arg1 string) string {
	mot := ""
	for i := 8; i < len(arg1); i++ {
		mot += string(arg1[i])
	}
	return mot
}
