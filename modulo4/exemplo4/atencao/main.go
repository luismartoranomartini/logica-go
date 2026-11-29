package main

import "fmt"

type Produto struct {
	Nome string
	Qtd  int
}

func main() {
	estoque := map[string]*Produto{"c1": {"Caneta", 10}}
	p := estoque["c1"]
	fmt.Println(estoque)
	fmt.Println(estoque["c1"])
	fmt.Println(*estoque["c1"])
	fmt.Printf("%s %d\n", p.Nome, p.Qtd)
}
