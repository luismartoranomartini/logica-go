package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func (p *Produto) Rotulo() string {
	if p == nil {
		return "(sem produto)"
	}
	return p.Nome
}

func (p *Produto) ValorOuZero() float64 {
	if p == nil {
		return 0
	}
	return float64(p.Qtd) * p.Preco
}

func main() {
	produtos := []*Produto{
		{"Caneta", 2.5, 10},
		nil,
		{"Régua", 4, 0},
	}
	for _, p := range produtos {
		fmt.Printf("%s %.2f\n", p.Rotulo(), p.ValorOuZero())
	}
}
