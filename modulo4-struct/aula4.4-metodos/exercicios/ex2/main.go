package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func (p *Produto) Repor(qtd int) {
	p.Qtd += qtd
}

func (p *Produto) Vender(qtd int) bool {
	if p.Qtd < qtd {
		return false
	}
	p.Qtd -= qtd
	return true
}

func main() {
	p := Produto{"Lápis", 1.2, 50}

	ok := p.Vender(30)
	fmt.Println(ok, p.Qtd)

	ok = p.Vender(30)
	fmt.Println(ok, p.Qtd)

	p.Repor(10)
	fmt.Println(p.Qtd)

	ok = p.Vender(30)
	fmt.Println(ok, p.Qtd)

	ok = p.Vender(1)
	fmt.Println(ok, p.Qtd)

}
