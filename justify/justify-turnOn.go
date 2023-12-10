package justify

import (
	"ascii-art-color/Errors"
	"os"
	"strings"
)

func JustifyTurnOn() {
	Justmapping := map[string]func(s, banner string){
		"left":    left,
		"right":   right,
		"center":  center,
		"justify": justify,
	}
	args := os.Args[1:]
	text := strings.Join(strings.Fields(args[1]), " ")
	Errors.Character(text)
	align := strings.TrimPrefix(args[0], "--align=")
	Errors.Unavailablalign(align)
	banner := "standard"

	// if len(args) != 2 {
	// 	banner = args[2]
	// }

	Errors.Banner(banner)
	banner += ".txt"
	space := Termsize() - lenofword(asciiart(text, banner, false))
	Errors.TextSize(space)
	tab := strings.Split(text, "\\n")
	for _, str := range tab {
		Justmapping[align](str, banner)
	}
}
