package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

type Estoque map[string]Produto

func (e Estoque) QtdTotal() int {
	total := 0
	for _, p := range e {
		total += p.Qtd
	}
	return total
}

func (e Estoque) Repor(cod string, qtd int) bool {
	if item, ok := e[cod]; ok {
		item.Qtd += qtd
		e[cod] = item
		return true
	}

	return false
}

func (e Estoque) SemEstoque() int {
	var qtdZero int
	for _, p := range e {
		if p.Qtd == 0 {
			qtdZero++
		}
	}
	return qtdZero
}

func main() {
	e := Estoque{"c1": {"Caneta", 2.5, 10}, "l1": {"Lápis", 1.2, 50}, "r1": {"Régua", 4, 0}}
	fmt.Println(e.SemEstoque(), e.QtdTotal())
	fmt.Println(e.Repor("r1", 7), e.Repor("zz", 1))
	fmt.Println(e.SemEstoque(), e.QtdTotal())

}
