package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func precoDe(estoque map[string]Produto, codigo string) (float64, bool) {
	cod, ok := estoque[codigo]
	if !ok {
		return 0, false
	}
	return cod.Preco, true
}

func main() {
	prod := map[string]Produto{
		"c1": {"Caneta", 5, 10},
		"l1": {"Lápis", 1.2, 50},
		"r1": {"Régua", 8, 100},
	}
	fmt.Println(precoDe(prod, "c1"))
	fmt.Println(precoDe(prod, "zz"))
}
