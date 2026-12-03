package main

import "fmt"

type A struct{ Versao int }
type B struct{ Versao int }

// C embute A e B: os dois têm Versao no MESMO nível

type C struct {
	A
	B
	Nome string
}

func main() {
	c := C{A{1}, B{2}, "x"}

	// qualificado, funciona
	fmt.Println(c.A.Versao, c.B.Versao)

	// c.Versao seria ambíguo (erro de compilação); só declarar C não dá erro
	fmt.Println(c.Nome)

	// Causa erro
	// fmt.Println(c.Versao)
}
