package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func main() {

	// valor do map é *Produto: um ponteiro para cada struct
	estoque := map[string]*Produto{
		"c1": {"Caneta", 2.5, 10},
		"l1": &Produto{"Lápis", 1.2, 50}, // redundância
	}

	// alterar o campo direto funciona: o map guarda o ponteiro, e o struct é o apontado
	estoque["c1"].Qtd += 5
	fmt.Println(*estoque["c1"])

	// range: p é uma cópia do ponteiro, mas aponta para o MESMO struct
	for _, p := range estoque {
		p.Qtd *= 2
	}
	fmt.Println(*estoque["c1"], *estoque["l1"])

	// chave ausente: o valor zero de um ponteiro é nil
	p, ok := estoque["zz"]
	fmt.Println(p == nil, ok)
	if p, ok := estoque["l1"]; ok {
		fmt.Println(p.Nome, p.Qtd)
	}
}
