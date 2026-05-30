package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// En esté pset debo crear una función que convierta los :) y :( en 🙂 y 🙁
// creando una función llamada 'convert' y luego llamandola en la función 'main'
func convert(txt string) string {
	// creamos un replacer que detecte :) y :( y los convierta en 🙂 y 🙁
	replacer := strings.NewReplacer(
		":)", "🙂",
		":(", "🙁",
	)
	// hacemos que nuestro replacer reemplace los strings establecidos en el argumento txt y retorne el texto
	return replacer.Replace(txt)

}
func main() {
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	fmt.Println(convert(text))
}
