package main

import (
	"fmt"
)

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

type Lista []Produto

func (l *Lista) Adicionar(p Produto) {
	*l = append(*l, p)
}

func (l Lista) Total() float64 {
	total := 0.0
	for _, p := range l {
		total += float64(p.Qtd) * p.Preco
	}
	return total
}

func (l Lista) MaisCaro() (Produto, bool) {
	if len(l) == 0 {
		return Produto{}, false
	}
	maior := l[0]
	for _, p := range l[1:] {
		if p.Preco > maior.Preco {
			maior = p
		}
	}
	return maior, true
}

func main() {
	var l Lista
	fmt.Println(l.MaisCaro())

	l.Adicionar(Produto{"Caneta", 2.5, 10})
	l.Adicionar(Produto{"Lápis", 1.2, 50})

	total := l.Total

	l.Adicionar(Produto{"Régua", 4.0, 5})
	fmt.Printf("%.2f %.2f\n", total(), l.Total())

	fmt.Println(len(l))

	fmt.Println(l.MaisCaro())

}
