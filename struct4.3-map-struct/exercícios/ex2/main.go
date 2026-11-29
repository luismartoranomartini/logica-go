package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func vender(estoque map[string]Produto, codigo string, qtd int) bool {
	p, ok := estoque[codigo]
	if !ok {
		return false
	}

	if p.Qtd < qtd {
		return false
	}

	p.Qtd -= qtd
	estoque[codigo] = p
	return true
}

func main() {
	estoque := map[string]Produto{
		"c1": {"Caneta", 2.5, 10},
		"l1": {"Lápis", 1.2, 50},
		"r1": {"Régua", 4, 0},
	}
	fmt.Println(vender(estoque, "c1", 4), estoque["c1"])
	fmt.Println(vender(estoque, "c1", 20), estoque["c1"])

	fmt.Println(vender(estoque, "zz", 1), len(estoque))
}
