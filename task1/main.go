package main

import (
	"fmt"
	"strings"
)

var depth int

func indent() string {
	return strings.Repeat("  ", depth)
}

func trace(name string) func() {
	fmt.Printf("%s-> %s\n", indent(), name)
	depth++
	return func() {
		depth--
		fmt.Printf("%s<- %s\n", indent(), name)
	}
}

func fib(n int) int {
	defer trace(fmt.Sprintf("fib(%d)", n))()
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

/* 
Explanation
In defer trace("x")(), the function value and its arguments are evaluated
 immediately, so trace("x") runs at the start and prints "->". Only the call
to the returned function is deferred, so it prints "<-" when the caller returns. */

func copyBook(id int) (status string) {
	defer trace(fmt.Sprintf("copyBook(%d)", id))()
	defer func() { status += " (cleanup done)" }()

	fmt.Println("open source")
	defer fmt.Println("close source")
	if id <= 0 {
		return "invalid id"
	}

	fmt.Println("open target")
	defer fmt.Println("close target")
	return "copied"
}

func main() {
	fmt.Println("fib(3) =", fib(3))
	fmt.Println("status:", copyBook(7))
	fmt.Println("status:", copyBook(0))
}