// Lesson 01: Diagnostic. Predict each output BEFORE running:
//
//	go run ./00-basics/01-diagnostic
package main

import (
	"errors"
	"fmt"
	"io"
)

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

func getErr() error {
	var p *MyErr = nil
	return p
}

func double() (r int) {
	defer func() { r *= 2 }()
	return 3
}

func add(s []int) {
	s = append(s, 4)
	s[0] = 100
}

type item struct{ n int }

func main() {
	// Q1: append through a sub-slice
	a := []int{1, 2, 3, 4}
	b := a[:2]
	b = append(b, 99)
	fmt.Println("Q1:", a, b)

	// Q2: full slice expression
	a = []int{1, 2, 3, 4}
	b = a[:2:2]
	b = append(b, 99)
	fmt.Println("Q2:", a, b)

	// Q3: nil pointer inside an interface
	fmt.Println("Q3:", getErr() == nil)

	// Q4: defer and named results
	fmt.Println("Q4:", double())

	// Q5: range copies values
	items := []item{{1}, {2}}
	for _, it := range items {
		it.n *= 10
	}
	fmt.Println("Q5:", items)

	// Q6: loop variable capture (go.mod says go 1.24)
	var fns []func()
	for i := 0; i < 3; i++ {
		fns = append(fns, func() { fmt.Print(i) })
	}
	fmt.Print("Q6: ")
	for _, f := range fns {
		f()
	}
	fmt.Println()

	// Q7: strings are bytes, range yields runes
	s := "héllo"
	fmt.Print("Q7: len=", len(s), " indexes=")
	for i := range s {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// Q8: receiving from a closed buffered channel
	ch := make(chan int, 2)
	ch <- 1
	close(ch)
	v1, ok1 := <-ch
	v2, ok2 := <-ch
	fmt.Println("Q8:", v1, ok1, v2, ok2)

	// Q9: append inside a function with spare capacity
	sl := make([]int, 3, 10)
	add(sl)
	fmt.Println("Q9:", sl, len(sl), sl[:4])

	// Q10: wrapped errors
	err := fmt.Errorf("reading config: %w", io.EOF)
	fmt.Println("Q10:", errors.Is(err, io.EOF), err == io.EOF)
}
