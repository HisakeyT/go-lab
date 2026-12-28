package main

import (
	"crypto/sha256"
	"fmt"
)

func sameHash(left, right []byte) bool {
	return sha256.Sum256(left) == sha256.Sum256(right)
}

func main() {
	fmt.Println("original == copied:", sameHash([]byte("hello"), []byte("hello")))
	fmt.Println("original == changed:", sameHash([]byte("hello"), []byte("Hello")))
}
