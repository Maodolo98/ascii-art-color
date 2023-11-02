package main

import (
	"os"
	"ascii-art-color/outils"
)

func main() {
	//var file, text string

	args := os.Args[1:]

	outils.TestInput(args)

}
