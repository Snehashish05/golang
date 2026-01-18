package main

import "fmt"

func main() {
	fmt.Println("Structs in golang")
	// no inheritance in golang; No super or parent

	snehashish := User{"Snehashish", "snehashish@go.dev", true, 22}
	fmt.Println(snehashish)
	fmt.Printf("snehashish details are: %+v\n", snehashish)
	fmt.Printf("Name is %v and email is %v.\n", snehashish.Name, snehashish.Email)
	snehashish.GetStatus()
	snehashish.NewMail()
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus(){
	fmt.Println("Is user active: ", u.Status)
}

func (u User) NewMail(){
	u.Email = "test@go.dev"
	fmt.Println("Email of this user is: ", u.Email)
}