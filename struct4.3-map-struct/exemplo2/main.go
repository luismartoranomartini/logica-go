package main

import "fmt"

type Produto struct {
	Nome  string
	PReco float64
	Qtd   int
}

// repor soma qtd ao produto da chave: copia, altera a cópia e grava de volta
func repor(estoque map[string]Produto, chave string, qtd int) bool {
	p, ok := estoque[chave]
	if !ok {
		return false
	}
	p.Qtd += qtd
	estoque[chave] = p
	return true
}

func main() {
	estoque := map[string]Produto{
		"c1": {"Caneta", 2.5, 10},
		"l1": {"Lápis", 1.2, 50},
	}

	fmt.Println(repor(estoque, "c1", 5), estoque["c1"])
	fmt.Println(repor(estoque, "zz", 5), len(estoque))
	fmt.Println(repor(estoque, "c1", -15), estoque["c1"])
}
