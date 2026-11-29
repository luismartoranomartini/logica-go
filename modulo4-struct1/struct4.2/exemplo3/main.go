package main

import "fmt"

type Livro struct {
	Titulo  string
	Paginas int
}

func maioresQue(livros []Livro, n int) []Livro {
	var resultado []Livro
	for _, l := range livros {
		if l.Paginas > n {
			resultado = append(resultado, l)
		}
	}
	return resultado
}

func main() {
	livros := []Livro{{"Go", 300}, {"Dados", 120}, {"Redes", 200}}

	r := maioresQue(livros, 150) // alguns
	fmt.Println(r, len(r))

	r = maioresQue(livros, 1000) // nenhum
	fmt.Println(r, len(r), r == nil)

	r = maioresQue(livros, 0) // todos
	fmt.Println(r, len(r))

	r = maioresQue(nil, 0) // slice vazio de entrada
	fmt.Println(r, len(r))
}
