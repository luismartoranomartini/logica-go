package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// Lista é um tipo cujo tipo base é um slice
type Lista []Produto

func (l *Lista) Adicionar(p Produto) {
	*l = append(*l, p)
}

func (l Lista) Total() float64 {
	t := 0.0
	for _, p := range l {
		t += float64(p.Qtd) * p.Preco
	}
	return t
}

// Carrinho embute a Lista: herda (promove) os métodos dela
type Carrinho struct {
	Lista
	Dono string
}

func main() {
	var c Carrinho
	c.Dono = "Ana"

	c.Adicionar(Produto{"Caneta", 2.5, 10})
	c.Adicionar(Produto{"Lápis", 1.2, 50})

	fmt.Printf("%.2f\n", c.Total())
	fmt.Println(len(c.Lista), c.Dono)
}
