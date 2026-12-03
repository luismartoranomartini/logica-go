package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// ZerarErrado tem receptor por VALOR: p é uma cópia, então a alteração se perde
func (p Produto) ZerarErrado() {
	p.Qtd = 0
}

// Zerar tem receptor por PONTEIRO: p aponta para o original
func (p *Produto) Zerar() {
	p.Qtd = 0
}

// Repor soma qtd ao estoque do produto original
func (p *Produto) Repor(qtd int) {
	p.Qtd += qtd
}

// Vender desconta qtd; devolve false e não altera nada se o estoque não basta
func (p *Produto) Vender(qtd int) bool {
	if qtd > p.Qtd {
		return false
	}
	p.Qtd -= qtd
	return true
}

func main() {
	p := Produto{"Caneta", 2.5, 10}

	p.ZerarErrado()
	fmt.Println("depois de ZerarErrado:", p)

	p.Repor(5)
	fmt.Println("depois de Repor(5):", p)

	ok := p.Vender(15)
	fmt.Println("Vender(15):", ok, p)

	p.Repor(7)
	p.Zerar()
	fmt.Println("depois de Zerar:", p)
}
