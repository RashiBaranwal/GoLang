package main

import "fmt"

const age = 30

//const values cannot be changed further after declaration

//shorthand way of defining variable is not allowed in outside of the main function

func main() {
	const name = "golangua"
	const myage = 21
	fmt.Println(name)
	fmt.Println(myage)

	//When we need to define multiple const variables

	const (
		port = 5000
		host = "localhost"
	)
}