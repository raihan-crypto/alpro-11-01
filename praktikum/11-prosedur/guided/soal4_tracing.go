package main

import "fmt"

// a) in b,c : integer
func procB_a(b, c int) {
	b = b + c
	c = b + b + c
}

// b) in b : integer, in/out c : integer
func procB_b(b int, c *int) {
	b = b + *c
	*c = b + b + *c
}

// c) in/out b: integer, in c : integer
func procB_c(b *int, c int) {
	*b = *b + c
	c = *b + *b + c
}

// d) in/out b,c : integer
func procB_d(b, c *int) {
	*b = *b + *c
	*c = *b + *b + *c
}

func main() {
	var a int

	// Test a)
	fmt.Println("Test a) in b,c : integer")
	a = 10
	procB_a(a, a)
	fmt.Printf("output(a) = %d\n\n", a)

	// Test b)
	fmt.Println("Test b) in b : integer, in/out c : integer")
	a = 10
	procB_b(a, &a)
	fmt.Printf("output(a) = %d\n\n", a)

	// Test c)
	fmt.Println("Test c) in/out b: integer, in c : integer")
	a = 10
	procB_c(&a, a)
	fmt.Printf("output(a) = %d\n\n", a)

	// Test d)
	fmt.Println("Test d) in/out b,c : integer")
	a = 10
	procB_d(&a, &a)
	fmt.Printf("output(a) = %d\n\n", a)
}
