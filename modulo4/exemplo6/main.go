package main

import "fmt"

// Total acumula a quantidade e o valor vendido de um produto
type Total struct {
	Qtd   int
	Valor float64
}

// Venda é uma linha de venda
type Venda struct {
	Nome  string
	Qtd   int
	Preco float64
}

func main() {
	vendas := []Venda{
		{"Caneta", 2, 2.5},
		{"Lápis", 5, 1.2},
		{"Caneta", 3, 2.5},
		{"Régua", 1, 4},
		{"Lápis", 1, 1.2},
	}

	// versão 1: map de valores: copia, altera, grava de volta
	// chave ausente devolve Total zerado, então não precisa de if

	v := make(map[string]Total)
	for _, x := range vendas {
		t := v[x.Nome]
		t.Qtd += x.Qtd
		t.Valor += float64(x.Qtd) * x.Preco
		v[x.Nome] = t
	}

	// versão 2: map de ponteiros: cria o struct na primeira vez e altera pelo ponteiro
	p := make(map[string]*Total)
	for _, x := range vendas {
		t, ok := p[x.Nome]
		if !ok {
			t = &Total{}
			p[x.Nome] = t
		}
		t.Qtd += x.Qtd
		t.Valor += float64(x.Qtd) * x.Preco
	}

	// a ordem fixa vem de um slice de nomes (a ordem do range em map é aleatória)
	for _, nome := range []string{"Caneta", "Lápis", "Régua"} {
		fmt.Println(nome, v[nome], *p[nome])
	}
}
