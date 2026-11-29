package main

import "fmt"

type Livro struct {
	Titulo  string
	Paginas int
}

func buscar(livros []Livro, titulo string) (Livro, bool) {
	for _, l := range livros {
		if l.Titulo == titulo {
			return l, true
		}
	}
	return Livro{}, false
}

func main() {
	livros := []Livro{{"Go", 300}, {"Dados", 120}, {"Go", 999}}

	l, ok := buscar(livros, "Dados") // existe
	fmt.Println(l, ok)

	l, ok = buscar(livros, "Redes") // não existe
	fmt.Println(l, ok)

	l, ok = buscar(livros, "Go") // título repetido: devolve o primeiro
	fmt.Println(l, ok)

	l, ok = buscar(nil, "Go") // slice vazio
	fmt.Println(l, ok)
}
