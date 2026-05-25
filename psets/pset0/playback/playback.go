// https://cs50.harvard.edu/python/psets/0/playback/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Preparamos el lector
	lector := bufio.NewReader(os.Stdin)

	// Guardamos lo que capte el lector hasta que haya un salto de linea
	playback, _ := lector.ReadString('\n')

	// Reemplazamos los espacios " " con "..."
	fmt.Print(strings.ReplaceAll(playback, " ", "..."))
}
