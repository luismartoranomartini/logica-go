package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func reajustar(estoque map[string]Produto, perc float64) {
	for i, p := range estoque {
		acrescimo := p.Preco * (perc / 100)
		p.Preco += acrescimo
		estoque[i] = p
	}

}

func main() {
	estoque := map[string]Produto{
		"c1": {"Caneta", 2.5, 10},
		"l1": {"Lápis", 1.2, 50},
		"r1": {"Régua", 4, 0},
	}

	reajustar(estoque, 10)
	fmt.Printf("%s %.2f\n", "c1", estoque["c1"].Preco)
	fmt.Printf("%s %.2f\n", "l1", estoque["l1"].Preco)
	fmt.Printf("%s %.2f\n", "r1", estoque["r1"].Preco)
}
