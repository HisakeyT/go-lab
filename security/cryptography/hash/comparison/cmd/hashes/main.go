package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"fmt"
	"hash"
)

func main() {
	input := []byte("hello")
	algorithms := []struct {
		name string
		h    hash.Hash
	}{
		{"MD5", md5.New()},
		{"SHA-1", sha1.New()},
		{"SHA-256", sha256.New()},
		{"SHA-512", sha512.New()},
		{"SHA3-256", sha3.New256()},
	}

	for _, algorithm := range algorithms {
		algorithm.h.Write(input)
		sum := algorithm.h.Sum(nil)
		fmt.Printf("%s (%d bytes): %x\n\n", algorithm.name, len(sum), sum)
	}
}
