package main

import "fmt"

type Registro struct {
	Criado string
	Versao int
}

func (r *Registro) Atualizar() {
	r.Versao++
}

// Pedido embute um PONTEIRO para Registro
type Pedido struct {
	*Registro
	Cliente string
}

func main() {
	reg := &Registro{"2026-11-01", 1}

	// dois pedidos apontam para o MESMO Registro
	a := Pedido{reg, "Ana"}
	b := Pedido{reg, "Bruno"}

	a.Atualizar()
	fmt.Println(a.Versao, b.Versao, reg.Versao)

	// copiar o Pedido copia só o ponteiro: continua o mesmo Registro
	c := a
	c.Atualizar()
	fmt.Println(a.Versao, c.Versao)

	// com o ponteiro embutido nil, o campo promovido não existe de verdade
	var sem Pedido
	fmt.Println(sem.Registro == nil)

}
