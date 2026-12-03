package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// ValorEstoque: receptor por valor
func (p Produto) ValorEstoque() float64 {
	return float64(p.Qtd) * p.Preco
}

// Repor: receptor por ponteiro
func (p *Produto) Repor(qtd int) {
	p.Qtd += qtd
}

func main() {
	p := Produto{"Caneta", 2.5, 10}

	valor := p.ValorEstoque
	repor := p.Repor

	p.Qtd = 20
	fmt.Println(valor())
	fmt.Println(p.ValorEstoque())

	repor(5)
	fmt.Println(p.Qtd)

	f := Produto.ValorEstoque
	fmt.Println(f(p))
	g := (*Produto).Repor
	g(&p, 5)
	fmt.Println(p.Qtd)
}
