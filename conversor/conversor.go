package conversor

import "fmt"

func Convertir(dolares float64, moneda string) {
	var resultado float64

	switch moneda {
	case "EUROS":
		resultado = dolares * 0.93
	case "LIBRAS":
		resultado = dolares * 0.80
	case "WONES":
		resultado = dolares * 1370
	case "BTC":
		resultado = dolares * 0.000015
	default:
		fmt.Println("moneda no valida")
		return
	}
	fmt.Printf("%.2f USD son %.4f %s\n", dolares, resultado, moneda)
}
