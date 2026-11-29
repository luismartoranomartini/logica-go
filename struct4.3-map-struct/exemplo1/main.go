package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func main() {
	// chave = código (texto), valor = Produto inteiro
	estoque := map[string]Produto{
		"c1": {"Caneta", 2.5, 10},
		"l1": {"Lápis", 1.2, 50},
	}

	fmt.Println(estoque["c1"], len(estoque))
	fmt.Printf("%+v\n", estoque["zz"])
	p, ok := estoque["zz"]
	fmt.Println(p, ok)

	// ler devolve uma CÓPIA: alterar a cópia não altera o map
	copia := estoque["c1"]
	copia.Qtd = 0
	fmt.Println("map:", estoque["c1"], "| cópia:", copia)

	// escrever na chave troca o struct inteiro
	estoque["c1"] = Produto{"Caneta azul", 3, 8}
	fmt.Println(estoque["c1"])

	delete(estoque, "l1")
	fmt.Println(len(estoque))
}
