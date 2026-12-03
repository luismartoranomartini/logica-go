package main

import "fmt"

type Registro struct {
	Criado string
	Versao int
}

func (r Registro) Resumo() string {
	return fmt.Sprintf("criado em %s, versao %d", r.Criado, r.Versao)
}

func (r *Registro) Atualizar() {
	r.Versao++
}

type Produto struct {
	Registro
	Nome string
}

// mostrar recebe um Registro, e não um Produto
func mostrar(r Registro) string {
	return "[" + r.Resumo() + "]"
}

func main() {
	p := Produto{Registro{"2026-11-01", 1}, "Caneta"}

	// um Produto TEM um Registro, mas NÃO É um Registro: passa-se o campo
	fmt.Println(mostrar(p.Registro))

	// p.Registro é uma cópia quando atribuído a outra variável
	r := p.Registro
	r.Atualizar()
	fmt.Println(r.Versao, p.Versao)

	// chamado direto em p, altera o Registro de dentro de p
	p.Atualizar()
	fmt.Println(r.Versao, p.Versao)

}
