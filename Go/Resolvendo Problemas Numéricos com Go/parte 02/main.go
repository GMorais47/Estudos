package main

import (
	"fmt"
)

/*
Desafio: Você e seus colegas querem criar em formato de código uma antiga brincadeira:
Ao falar os números sempre que aparecer um múltiplo de 3, o participante deve falar "Pin" e nos
múltiplos de 5 o participante deve falar "Pan". Então, seu programa deve imprimir números de 1 a 100
e nos casos citados, não deve aparecer os números, mas sim o que o participante deve falar.
*/
func main() {
	for i := 1; i <= 100; i++ {
		fala := ""

		if i%3 == 0 {
			fala += "Pin"
		}
		if i%5 == 0 {
			fala += "Pan"
		}

		if fala == "" {
			fmt.Println(i)
		} else {
			fmt.Println(fala)
		}
	}
}
