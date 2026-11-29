package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func main() {
	p := &Produto{"Caneta", 2.5, 10}
	a := map[string]*Produto{"x": p, "y": p}

	a["x"].Qtd = 99
	fmt.Println(a["x"].Qtd, a["y"].Qtd)

	b := *p

	a["y"] = &b

	a["x"].Qtd = 1
	fmt.Println(a["x"].Qtd, a["y"].Qtd)
}
