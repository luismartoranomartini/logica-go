package main

import "fmt"

// Produto agrupa nome, preço e quantidade em estoque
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
	// 1) variável: p.Repor(1) vira (&p).Repor(1) sozinho
	p := Produto{"Caneta", 2.5, 10}
	pp := &p
	p.Repor(1)
	pp.Repor(1)
	fmt.Println("por valor", p.Qtd, "| por ponteiro", pp.Qtd)
	fmt.Println(pp.ValorEstoque())

	// 2) elemento de slice é endereçável
	ps := []Produto{{"Lápis", 1.2, 50}, {"Régua", 4, 0}}
	ps[1].Repor(3)
	fmt.Println(ps)

	// 3) variável do range é CÓPIA: o método altera a cópia
	for _, x := range ps {
		x.Repor(100)
	}
	fmt.Println(ps) // nada mudou

	// 4) pelo índice, altera o original
	for i := range ps {
		ps[i].Repor(100)
	}
	fmt.Println(ps)

}
