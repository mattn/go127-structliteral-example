package main

import "fmt"

type Base struct {
	ID   int
	Name string
}

type User struct {
	Base // embedded field
	Age  int
}

func main() {
	u := User{
		ID:   1,
		Name: "mattn",
		Age:  40,
	}

	fmt.Printf("%+v\n", u) // => {Base:{ID:1 Name:mattn} Age:40}
}
