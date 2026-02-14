// You can edit this code!
// Click here and start typing.
package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func cal(a int, b int) (int, int) {
	s := a + b
	m := a * b
	return s, m
}
func main() {

	c, m := cal(5, 6)
	r := add(1, 2)
	name := "Mehedi"
	fmt.Println(name)
	fmt.Println(r)
	fmt.Println("Sum:", c)
	fmt.Println("Product:", m)
}
