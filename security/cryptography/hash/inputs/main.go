package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

func main() {
	inputs := []string{"hello", "hello", "Hello", strings.Repeat("a", 100), ""}
	for i, input := range inputs {
		sum := sha256.Sum256([]byte(input))
		fmt.Printf("case %d:\ninput=%q\ninput size=%d bytes\nhash=%x\nhash size=%d bytes\n\n",
			i+1, input, len(input), sum, len(sum))
	}
}
