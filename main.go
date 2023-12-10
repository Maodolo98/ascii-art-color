package main

import (
	"ascii-art-color/justify"
	"ascii-art-color/outils"
	"os"
	"strings"
)

func main() {
	//var file, text string

	args := os.Args[1:]
	if ((len(args) == 3) || (len(args) == 2)) && strings.HasPrefix(args[0], "--align=") {
		justify.JustifyTurnOn()
		return
	}

	outils.TestInput(args)

}
