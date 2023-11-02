package outils

import (
	"strings"
)

func VerifExtension(s string, sub string) bool {
	text := strings.Split(s, ".")
	extension := text[len(text)-1]
	if strings.EqualFold(extension, sub) {
		return true
	}
	return false
}
