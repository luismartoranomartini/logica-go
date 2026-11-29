package main

import "fmt"

type Produto struct {
	Nome string
	Qtd  int
}

func main() {

	// map de valores: duas chaves, dois structs independentes
	v := map[string]Produto{}
	p := Produto{"Caneta", 10}
	v["a"] = p
	v["b"] = p
	p.Qtd = 99
	fmt.Println("valores:", v["a"].Qtd, v["b"].Qtd, p.Qtd)

	// map de ponteiros: duas chaves podem apontar para o MESMO struct
	m := map[string]*Produto{}
	q := &Produto{"Caneta", 10}
	m["a"] = q
	m["b"] = q
	m["a"].Qtd = 99
	fmt.Println("ponteiros:", m["a"].Qtd, m["b"].Qtd, q.Qtd)
}
