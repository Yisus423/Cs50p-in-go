package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// usamos la función NewReader para crear un lector de texto que vea a Stdin
	lector := bufio.NewReader(os.Stdin)

	// usamos la función ReadString diciendole que pare cuando encuentre un salto de línea y
	// guarde el texto en una variable llamada texto e ignoramos guardar el valor de error usando _
	texto, _ := lector.ReadString('\n')

	// convertimos el texto a minusculas y lo mostramos en pantalla
	fmt.Println(strings.ToLower(texto))

}
