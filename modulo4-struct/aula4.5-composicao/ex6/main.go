package main

import "fmt"

type Registro struct {
	Criado string
	Versao int
}

func (r *Registro) Atualizar() {
	r.Versao++
}

type Produto struct {
	Registro
	Nome string
}

func main() {
	ps := []Produto{
		{Registro{"2026-11-01", 1}, "Caneta"},
		{Registro{"2026-11-02", 1}, "Lápis"},
	}

	// elemento de slice é endereçável: altera o original
	ps[0].Atualizar()
	fmt.Println(ps[0].Versao, ps[1].Versao)

	// variável do range é cópia: altera a cópia
	for _, p := range ps {
		p.Atualizar()
	}
	fmt.Println(ps[0].Versao, ps[1].Versao)

	// pelo índice, altera o original
	for i := range ps {
		ps[i].Atualizar()
	}
	fmt.Println(ps[0].Versao, ps[1].Versao)
}
