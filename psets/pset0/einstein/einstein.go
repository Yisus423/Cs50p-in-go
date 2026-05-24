package main

import (
	"fmt"
	"math"
)

func main() {
	// c representa la velocidad de la luz (apróximadamente es 300000000 m/s)
	const c float64 = 300000000

	// m representa la masa (variable pedida al usuario y medida en kilogramos)
	var m float64
	fmt.Print("m: ")
	fmt.Scanln(&m)

	// E representa la energía (variable resultante de mc^2 medible en Joules)
	// En Go para elevar al cuadrado usamos math.Pow(base, exponente)
	E := m * math.Pow(c, 2)

	// Mostramos el resultado (usando %f para formatear el número flotante)
	fmt.Printf("E: %.0f\n", E)

}
