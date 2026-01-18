package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main(){
	var password string
	fmt.Printf("Please enter your password : ")
	fmt.Scanln(&password)

	hash, _ := passwordhashing.HashPassword(password)

    fmt.Println("Password:", password)
    fmt.Println("Hash:    ", hash)

    match := passwordhashing.VerifyPassword(password, hash)
    fmt.Println("Match:   ", match)
}