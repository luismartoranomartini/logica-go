package main

import "fmt"

// A tem String() com receptor por valor
type A struct{ N int }

func (a A) String() string { return fmt.Sprintf("A#%d", a.N) }

// B tem String() com receptor por ponteiro
type B struct{ N int }

func (b *B) String() string { return fmt.Sprintf("B#%d", b.N) }

func main() {
	a := A{1}
	fmt.Println(a, &a)

	b := B{2}
	fmt.Println(b, &b)
}
