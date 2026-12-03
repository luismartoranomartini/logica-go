package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// ValorEstoque devolve quanto vale o estoque do produto (quantidade x preço)
// (p Produto) é o RECEPTOR: o produto sobre o qual o método é chamado
func (p Produto) ValorEstoque() float64 {
	return float64(p.Qtd) * p.Preco
}

// EmFalta diz se o estoque do produto acabou
func (p Produto) EmFalta() bool {
	return p.Qtd == 0
}

// Descricao monta um texto com os dados do produto
func (p Produto) Descricao() string {
	return fmt.Sprintf("%s: %d un. a R$ %.2f", p.Nome, p.Qtd, p.Preco)
}

func main() {
	produtos := []Produto{
		{"Caneta", 2.5, 10},
		{"Lápis", 1.2, 50},
		{"Régua", 4, 0}, // estoque zerado
	}

	for _, p := range produtos {
		// o método é chamado com ponto, como um campo: p.ValorEstoque()
		fmt.Printf("%s | valor: %.2f | en falta: %t\n", p.Descricao(), p.ValorEstoque(), p.EmFalta())
	}

	// struct com valor zero também tem os métodos
	var vazio Produto
	fmt.Printf("%q %.2f %t\n", vazio.Descricao(), vazio.ValorEstoque(), vazio.EmFalta())
}
