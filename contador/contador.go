package contador

import (
	"fmt"
	"strings"
)

func Contar_Vocales(frase string) {
	frase = strings.ToLower(frase)

	vocales := map[rune]int{
		'a': 0,
		'e': 0,
		'i': 0,
		'o': 0,
		'u': 0,
	}
	for _, letra := range frase {
		if _, existe := vocales[letra]; existe {
			vocales[letra]++
		}
	}
	for a, b := range vocales {
		fmt.Printf("la vocal %c aparece %d veces\n", a, b)
	}
}
