package main

import "os"

func main() {
	//var file, text string

	args := os.Args[1:]
	// args := []string{}
	// args = append(args, "--color=red")
	// args = append(args, "on")
	// args = append(args, "open")

	TestInput(args)

}
