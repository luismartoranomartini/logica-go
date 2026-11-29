package main

import "fmt"

type Total struct {
	Qtd   int
	Valor float64
}

type Venda struct {
	Nome  string
	Qtd   int
	Preco float64
}

func acumular(vendas []Venda) map[string]Total {
	mapa := make(map[string]Total)

	for _, item := range vendas {
		atual := mapa[item.Nome]

		atual.Qtd += item.Qtd
		atual.Valor += float64(item.Qtd) * item.Preco
		mapa[item.Nome] = atual
	}
	return mapa
}

func maiorValor(totais map[string]Total) (string, Total) {
	var maior string
	var vencedor Total
	primeiro := true

	for i, t := range totais {
		if primeiro || t.Valor > vencedor.Valor {
			maior = i
			vencedor = t
			primeiro = false
		}
	}
	return maior, vencedor
}

func main() {
	vendas := []Venda{
		{"Caneta", 2, 2.5},
		{"Lápis", 5, 1.2},
		{"Caneta", 3, 2.5},
		{"Régua", 1, 4},
		{"Lápis", 1, 1.2},
		{"Régua", 4, 4},
	}

	totais := acumular(vendas)
	nome, maior := maiorValor(totais)

	fmt.Println(len(totais), nome, maior)
}
