package main

import "fmt"

type Registro struct {
	Criado string
	Versao int
}

// Resumo: receptor por valor, só lê
func (r Registro) Resumo() string {
	return fmt.Sprintf("criado em %s, versao %d", r.Criado, r.Versao)
}

// Atualizar: receptor por ponteiro, sobe a versão
func (r *Registro) Atualizar() {
	r.Versao++
}

// Produto EMBUTE Registro: o campo não tem nome, só o tipo
type Produto struct {
	Registro
	Nome  string
	Preco float64
	Qtd   int
}

// Cliente também embute Registro: o código de Registro é reaproveitado
type Cliente struct {
	Registro
	Nome  string
	Email string
}

func main() {
	p := Produto{Registro: Registro{"2026-11-01", 1}, Nome: "Caneta", Preco: 2.5, Qtd: 10}
	c := Cliente{Registro{"2026-11-05", 3}, "Ana", "ana@email.com"}

	// campo promovido: dois jeitos de chegar no mesmo valor
	fmt.Println(p.Versao, p.Registro.Versao)

	// método promovido: p.Resumo() é p.Registro.Resumo()
	fmt.Println(p.Resumo())

	// método de ponteiro promovido: p é variável, o Go faz o & sozinho
	p.Atualizar()
	p.Atualizar()
	fmt.Println(p.Versao)

	// o mesmo código serve para o outro tipo
	c.Atualizar()
	fmt.Println(c.Resumo())

	// %+v mostra a estrutura: o Registro aparece como um campo de nome Registro
	fmt.Printf("%+v\n", p)
}
