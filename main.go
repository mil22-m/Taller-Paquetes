package main

import (
	"TALLER/contador"
	"TALLER/conversor"
	"fmt"
)

func main() {
	var opcion int
	fmt.Println("escoger una opcion")
	fmt.Println("1. conversor de monedas")
	fmt.Println("2. contador de vocales")

	fmt.Scanln(&opcion)

	switch opcion {
	case 1:
		var dolares float64
		var moneda string
		fmt.Print("ingrese la cantidad en dolares: ")
		fmt.Scanln(&dolares)
		fmt.Print("ingrese el tipo de moneda WONES, LIBRAS, EUROS o BTC: ")
		fmt.Scanln(&moneda)
		conversor.Convertir(dolares, moneda)
	case 2:
		var frase string
		fmt.Print("ingrese la frase: ")
		fmt.Scanln(&frase)
		contador.Contar_Vocales(frase)
	default:
		fmt.Println("numero no valido")
	}
}
