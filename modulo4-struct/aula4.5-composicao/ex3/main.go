package main

import "fmt"

type Etiqueta struct {
	Nome string
}

type Registro struct {
	Criado string
	Versao int
}

func (r Registro) Resumo() string {
	return fmt.Sprintf("criado em %s, versão %d", r.Criado, r.Versao)
}

// Descrever chama Resumo DENTRO de Registro
func (r Registro) Descrever() string {
	return "[" + r.Resumo() + "]"
}

// Produto embute Etiqueta e Registro e tem um Nome próprio
type Produto struct {
	Etiqueta
	Registro
	Nome string
}

// Resumo de Produto "esconde" o Resumo promovido de Registro
func (p Produto) Resumo() string {
	return "produto " + p.Nome + ": " + p.Registro.Resumo()
}

func main() {
	p := Produto{Etiqueta{"etiqueta-A"}, Registro{"2026-11-01", 1}, "Caneta"}

	// mesmo nome em níveis diferentes: vale o mais raso (o do próprio Produto)
	fmt.Println(p.Nome)
	fmt.Println(p.Etiqueta.Nome)

	// CUIDADO: Descrever é de Registro e chama o Resumo de Registro, não o de Produto
	fmt.Println(p.Descrever())
}
