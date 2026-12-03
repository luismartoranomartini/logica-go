package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

func venderPtr(m map[string]*Produto, codigo string, qtd int) bool {
	p, ok := m[codigo]
	if !ok {
		return false
	}
	if p == nil {
		return false
	}

	if p.Qtd < qtd {
		return false
	}

	p.Qtd -= qtd

	return true
}

func main() {
	m := map[string]*Produto{"c1": {"Caneta", 2.5, 10}, "r1": {"Régua", 4, 0}}

	fmt.Println(venderPtr(m, "c1", 4), *m["c1"])
	fmt.Println(venderPtr(m, "r1", 1), *m["r1"])
	fmt.Println(venderPtr(m, "zz", 4), len(m))
}
