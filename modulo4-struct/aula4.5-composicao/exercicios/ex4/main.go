package main

import "fmt"

type Etiqueta struct {
	Nome string
}

type Registro struct {
	Versao int
}

func (r Registro) Resumo() string {
	return fmt.Sprintf("versão %d", r.Versao)
}

func (r Registro) Descrever() string {
	return "[" + r.Resumo() + "]"
}

type Produto struct {
	Etiqueta
	Registro
	Nome string
}

func (p Produto) Resumo() string {
	return fmt.Sprintf("produto %s, %s", p.Nome, p.Registro.Resumo())
}

func main() {
	p := Produto{Etiqueta{Nome: "etiqueta-A"}, Registro{2}, "Caneta"}
	fmt.Println(p.Nome)
	fmt.Println(p.Etiqueta.Nome)
	fmt.Println(p.Resumo())
	fmt.Println(p.Descrever())
}
