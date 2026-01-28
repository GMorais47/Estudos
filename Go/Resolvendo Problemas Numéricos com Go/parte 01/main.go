package main

import "fmt"

/*
Desafio: Você e seus colegas querem criar um código que exiba todos os números entre 1 e 100
que são divisiveis por 3.
*/
func main() {
	divisor := 3

	for i := 1; i <= 100; i++ {
		if i%divisor == 0 {
			fmt.Printf("O número %v é divisível por %v!\n", i, divisor)
		}
	}
}
