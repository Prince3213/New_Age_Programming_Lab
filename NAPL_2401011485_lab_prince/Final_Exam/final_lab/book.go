package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price -= b.Price * (percent / 100)
}

func main() {
	b1 := Book{Title: "The Go Programming Language", Price: 500.0, Copies: 4}
	b2 := Book{Title: "Concurrency in Go", Price: 400.0, Copies: 3}

	fmt.Printf("%s Total Value: %.2f\n", b1.Title, b1.TotalValue())
	fmt.Printf("%s Total Value: %.2f\n", b2.Title, b2.TotalValue())

	b1.ApplyDiscount(10)

	fmt.Printf("\nAfter 10%% discount on %s:\n", b1.Title)
	fmt.Printf("New Price: %.2f\n", b1.Price)
	fmt.Printf("New Total Value: %.2f\n", b1.TotalValue())
}
