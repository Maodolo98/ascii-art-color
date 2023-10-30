package main

import (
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
		fmt.Println("Usage: [OPTION] [STRING] [BANNER]")
		os.Exit(0)
	}
	if len(args) == 1 && !HasFlag(args[0]) {
		text = args[0]
		file = "standard"
		Alaligne(text)
		dict, _ := Read(file + ".txt")
		
		PrintTerm(text, dict)
		os.Exit(0)
		//return
	}
	arg1 := args[0]

	if HasFlag(arg1) {
		sortie = RecupFile(arg1)
		//fmt.Println(sortie)

		if !VerifExtension(sortie, "txt") {
			fmt.Println("File extension error : use .txt")
			os.Exit(0)
		} else {
			if len(args) > 3 || len(args) < 1 {
				fmt.Println("usage: [OPTION] [STRING] [BANNER]")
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
			dict, _ := Read(file + ".txt")
			(PrintArt(text, dict, sortie))

		}
	}
	if HasFlagcol(arg1) {
		sortie = RecupFileColor(arg1)
		//fmt.Println(sortie)
		if len(args) > 4 || len(args) < 1 {
			fmt.Println("usage: [OPTION] [STRING] [BANNER]")
			return
		}
	
		if len(args) == 2 {
			text = args[1]
			file = "standard"
			Alaligne(text)
			dict, _ := Read(file +".txt")
			(PrintTermColore(text, dict, sortie))
		}
		if len(args) == 3 {
			text = args[2]
			tes = args[1]
			if text != "standard" && text != "thinkertoy" && text != "shadow" {
				Alaligne(text)
				dict, _ := Read("standard.txt")
				(PrintTermColor(text, dict, sortie, tes))
			}else{
				Alaligne(tes)
				dict, err := Read(text +".txt")
				if err != nil {
					
				}
				(PrintTermColore(tes, dict, sortie))
			}

		}
		if len(args) == 4 {
			tes = args[1]
			text = args[2]
			file = args[3]
			Alaligne(text)
			dict, _ := Read(file +".txt")
			(PrintTermColor(text, dict, sortie,tes))
		}
		

	} else {
		var file, text string

		args := os.Args[1:]
		if len(args) > 2 {
			fmt.Println("usage: [STRING] [BANNER]")
			fmt.Println("\n" + "EX: go run . something standard")
			return
		}

		if len(args) < 1 {
			fmt.Println("usage: [STRING] [BANNER]")
			fmt.Print("\n" + "EX: go run . something standard")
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
		dict, _ := Read(file + ".txt")
		PrintTerm(text, dict)
	}

}

func HasFlag(s string) bool {
	if strings.HasPrefix(s, "--output=") {
		return true
	} else if (strings.HasPrefix(s, "--output=")) && len(os.Args) != 1 {
		fmt.Println("usage: [OPTION] [STRING] [BANNER]")
		os.Exit(0)
	}
	return false
}

func HasFlagcol(s string) bool {
	if strings.HasPrefix(s, "--color=") {
		return true
	} else if (strings.HasPrefix(s, "--color=")) && len(os.Args) != 1 {
		fmt.Println("usage: [OPTION] [STRING] [BANNER]")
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
		fmt.Println("file can't be empty")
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
