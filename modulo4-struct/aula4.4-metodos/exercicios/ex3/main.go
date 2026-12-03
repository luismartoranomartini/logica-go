package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func (p Produto) Descricao() string {
	return fmt.Sprintf("%s: %d un. a R$ %.2f", p.Nome, p.Qtd, p.Preco)
}

func (p *Produto) Reajustar(perc float64) {
	p.Preco += p.Preco * (perc / 100)
}

func main() {
	ps := []Produto{
		{"Caneta", 2.5, 10},
		{"Lápis", 1.2, 50},
		{"Régua", 4, 0},
	}

	for _, p := range ps {
		p.Reajustar(50)
	}
	fmt.Printf("%.2f\n", ps[0].Preco)

	for i := range ps {
		ps[i].Reajustar(10)
	}
	for _, p := range ps {
		fmt.Println(p.Descricao())
	}
}
