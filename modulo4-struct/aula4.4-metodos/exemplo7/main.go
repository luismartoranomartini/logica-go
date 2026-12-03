package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// Estoque é um tipo novo cujo tipo base é um map
type Estoque map[string]Produto

// Vender: receptor por VALOR basta, porque o map é compartilhado (a cópia aponta para o mesmo map)
func (e Estoque) Vender(cod string, qtd int) bool {
	p, ok := e[cod]
	if !ok || p.Qtd < qtd {
		return false
	}
	p.Qtd -= qtd
	e[cod] = p
	return true
}

func (e Estoque) ValorTotal() float64 {
	total := 0.0
	for _, p := range e {
		total += float64(p.Qtd) * p.Preco
	}
	return total
}

// Lista é um tipo novo cujo tipo base é um slice
type Lista []Produto

// Adicionar precisa de receptor por PONTEIRO: o append pode criar um slice novo,
// e é preciso gravar esse slice novo na variável do chamador
func (l *Lista) Adicionar(p Produto) {
	*l = append(*l, p)
}

// AdicionarErrado tem receptor por valor: o append vale só para a cópia

func (l Lista) AdicionarErrado(p Produto) {
	l = append(l, p)
}

func main() {
	e := Estoque{"c1": {"Caneta", 2.5, 10}, "l1": {"Lápis", 1.2, 50}}
	fmt.Println(e.Vender("c1", 4), e["c1"].Qtd)
	fmt.Println(e.Vender("c1", 9), e["c1"].Qtd)
	fmt.Println(e.Vender("zz", 1), len(e))
	fmt.Printf("%.2f\n", e.ValorTotal())

	var l Lista // nil
	l.Adicionar(Produto{"Caneta", 2.5, 10})
	l.Adicionar(Produto{"Régia", 4, 0})
	fmt.Println(len(l))
	l.AdicionarErrado(Produto{"Lápis", 1.2, 50})
	fmt.Println(len(l))
}
