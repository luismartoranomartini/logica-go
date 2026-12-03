package main

import "fmt"

type Produto struct {
	Nome  string
	Preco float64
	Qtd   int
}

type Lista []Produto

func (l *Lista) Adicionar(p Produto) {
	*l = append(*l, p)
}

func (l Lista) Total() float64 {
	valor := 0.0
	for _, p := range l {
		valor += float64(p.Qtd) * p.Preco
	}
	return valor
}

type Carrinho struct {
	Lista
	Dono string
}

func (c Carrinho) Resumo() string {
	return fmt.Sprintf("%s: %d itens, total %.2f", c.Dono, len(c.Lista), c.Total())
}

func main() {
	carrinhos := map[string]*Carrinho{
		"c1": {Dono: "Ana"},
		"c2": {Dono: "Bruno"},
	}

	carrinhos["c1"].Adicionar(Produto{"Caneta", 2.5, 10})
	carrinhos["c1"].Adicionar(Produto{"Lápis", 1.2, 50})
	carrinhos["c2"].Adicionar(Produto{"Régua", 4, 5})

	chaves := []string{"c1", "c2", "c3"}
	for _, chave := range chaves {
		if c, existe := carrinhos[chave]; existe {
			fmt.Println(c.Resumo())
		} else {
			fmt.Printf("%s não existe\n", chave)
		}
	}
}
