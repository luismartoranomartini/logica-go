package main

import "fmt"

type Registro struct {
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
		{Nome: "Caneta", Registro: Registro{1}},
		{Nome: "Lápis", Registro: Registro{1}},
		{Nome: "Régua", Registro: Registro{1}},
	}

	ps[0].Atualizar()
	ps[0].Atualizar()

	for _, p := range ps {
		p.Atualizar()
	}

	for i := range ps {
		if ps[i].Nome == "Régua" {
			ps[i].Atualizar()
		}
	}

	for _, p := range ps {
		fmt.Println(p.Nome, p.Versao)
	}
}
