package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func (p Produto) ValorEstoque() float64 {
	return float64(p.Qtd) * p.Preco
}

func (p Produto) EmFalta() bool {
	return p.Qtd == 0
}

func main() {
	produtos := []Produto{
		{"Caneta", 2.5, 10},
		{"Lápis", 1.2, 50},
		{"Régua", 4, 0},
	}

	for _, p := range produtos {
		fmt.Printf("%s %.2f %t\n", p.Nome, p.ValorEstoque(), p.EmFalta())
	}

	var z Produto
	fmt.Printf("%q %.2f %t\n", z.Nome, z.ValorEstoque(), z.EmFalta())
}
