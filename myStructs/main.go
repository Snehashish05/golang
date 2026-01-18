package main

import "fmt"

func main() {
	fmt.Println("Structs in golang")
	// no inheritance in golang; No super or parent

	snehashish := User{"Snehashish", "snehashish@go.dev", true, 22}
	fmt.Println(snehashish)
	fmt.Printf("snehashish details are: %+v\n", snehashish)
	fmt.Printf("Name is %v and email is %v.", snehashish.Name, snehashish.Email)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
