// package main https://cs50.harvard.edu/python/psets/0/tip/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("How much was the meal? ")
	input, _ := reader.ReadString('\n')
	dollarsfloat := DollarsToFloat(input)

	fmt.Print("What percentage would you like to tip? ")
	input, _ = reader.ReadString('\n')
	percentfloat := PercentToFloat(input)

	// calculamos la propina
	tip := dollarsfloat * percentfloat
	fmt.Printf("Leave $%.2f", tip)
}

// DollarsToFloat elimina el símbolo '$' de un string y lo convierte a float64.
func DollarsToFloat(dollars string) float64 {
	dollars = strings.TrimSpace(dollars)
	dollars = strings.ReplaceAll(dollars, "$", "")
	val, _ := strconv.ParseFloat(dollars, 64)
	return val
}

// PercentToFloat elimina el símbolo '%' de un string, lo convierte a float64
// y divide el valor entre 100 para obtener el factor decimal.
func PercentToFloat(percent string) float64 {
	percent = strings.TrimSpace(percent)
	percent = strings.ReplaceAll(percent, "%", "")
	val, _ := strconv.ParseFloat(percent, 64)
	return val / 100
}
