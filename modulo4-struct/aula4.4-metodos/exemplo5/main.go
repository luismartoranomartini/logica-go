package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

// Disponivel verifica o próprio receptor antes de usar seus campos
// com receptor por ponteiro, o receptor PODE ser nil
func (p *Produto) Disponivel() bool {
	return p != nil && p.Qtd > 0
}

func main() {
	var semProduto *Produto              // ponteiro nil
	fmt.Println(semProduto.Disponivel()) // false, sem panic: o método trata o nil

	q := &Produto{"Caneta", 2.5, 10}
	fmt.Println(q.Disponivel()) // true

	z := &Produto{"Régua", 4, 0}
	fmt.Println(z.Disponivel()) // false
}
