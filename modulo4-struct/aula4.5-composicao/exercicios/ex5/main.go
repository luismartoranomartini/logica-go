package main

import "fmt"

type Registro struct {
	Versao int
}

func (r *Registro) Atualizar() {
	r.Versao++
}

type Pedido struct {
	*Registro
	Cliente string
}

func (p Pedido) Texto() string {
	if p.Registro == nil {
		return "sem registro"
	}
	return fmt.Sprintf("versão %d", p.Versao)
}

func main() {
	reg := &Registro{1}

	ana := Pedido{
		Registro: reg,
		Cliente:  "Ana",
	}
	bruno := Pedido{
		Registro: reg,
		Cliente:  "Bruno",
	}

	carla := Pedido{
		Cliente: "Carla",
	}

	ana.Atualizar()
	bruno.Atualizar()

	fmt.Println(ana.Texto(), bruno.Texto(), carla.Texto())

	d := ana
	d.Atualizar()
	fmt.Println(ana.Texto(), reg.Versao)
}
