package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func porValor(p Produto) {
	p.Qtd = 0
}

func porPonteiro(p *Produto) {
	p.Qtd = 0
}

func main() {
	n := 10
	pn := &n
	*pn = 20
	fmt.Println(n, *pn)

	p := Produto{"Caneta", 2.5, 10}
	porValor(p)
	fmt.Println("depois de porValor:", p)
	porPonteiro(&p)
	fmt.Println("depois de porPonteiro:", p)

	var q *Produto
	fmt.Println(q == nil)
}
