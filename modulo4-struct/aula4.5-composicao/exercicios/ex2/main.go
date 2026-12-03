package main

import "fmt"

type Registro struct {
	Criado string
	Versao int
}

func (r Registro) Resumo() string {
	return fmt.Sprintf("criado em %s, versão %d", r.Criado, r.Versao)
}

type Produto struct {
	Nome string
	Registro
}

type Cliente struct {
	Email string
	Registro
}

func main() {
	p := Produto{"Caneta", Registro{"2026-11-01", 1}}
	c := Cliente{"ana@email.com", Registro{"2026-11-05", 3}}

	fmt.Printf("%s: %s\n", p.Nome, p.Resumo())
	fmt.Printf("%s: %s\n", c.Email, c.Resumo())
}
