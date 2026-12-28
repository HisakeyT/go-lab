package main

import (
	"crypto/sha256"
	"fmt"
)

func main() {
	input := "hello"
	sum := sha256.Sum256([]byte(input))
	fmt.Printf("input: %q\n", input)
	fmt.Printf("hash: %x\n", sum)
	fmt.Printf("hash size: %d bytes\n", len(sum))
	fmt.Printf("hex size: %d characters\n", len(fmt.Sprintf("%x", sum)))
}
