package main

import "fmt"

type Endereco struct {
	Cidade string
	Estado string
}

type Pessoa struct {
	Endereco
	Nome string
}

func main() {
	p := Pessoa{Nome: "Ana", Endereco: Endereco{"Recife", "PE"}}

	fmt.Println(p.Nome, p.Cidade, p.Estado)
	fmt.Println(p.Endereco.Cidade)
	p.Cidade = "Olinda"
	fmt.Println(p.Endereco)
}
