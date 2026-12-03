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

func main() {
	// map de VALORES: elemento de map não é endereçável, então
	// copia, chama o método na cópia (variável é endereçável) e grava de volta
	estoque := map[string]Produto{"c1": {"Caneta", 2.5, 10}}
	p := estoque["c1"]
	p.Repor(5)
	estoque["c1"] = p
	fmt.Println(estoque["c1"])

	// map de PONTEIROS: o valor já é *Produto, o método é chamado direto
	m := map[string]*Produto{"c1": {"Caneta", 2.5, 10}}
	m["c1"].Repor(5)
	fmt.Println(*m["c1"])

	// chave ausente no map de ponteiros: nil; o comma-ok protege
	if q, ok := m["zz"]; ok {
		q.Repor(1)
	} else {
		fmt.Println("zz não existe, nada chamado")
	}
}
