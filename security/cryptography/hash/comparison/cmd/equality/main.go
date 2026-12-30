package main

import (
	"crypto/sha256"
	"crypto/sha3"
	"fmt"
)

func main() {
	input := []byte("hello")
	sha2Sum := sha256.Sum256(input)
	sha3Sum := sha3.Sum256(input)

	fmt.Println("same algorithm:", sha2Sum == sha256.Sum256(input))
	fmt.Println("different algorithms:", sha2Sum == sha3Sum)
}
