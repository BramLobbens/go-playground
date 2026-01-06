package main

import (
	"fmt"

	"github.com/BramLobbens/go-playground/internal/hashtable"
)

func main() {
	vals := []string{"apple", "banana", "cherry", "date"}
	ht := hashtable.NewHashTable(len(vals))

	ht.Insert(vals[0])

	res, ok := ht.Search(vals[0])
	if !ok {
		fmt.Printf("Key not found\n")
		return
	}
	fmt.Printf("%v\n", &res)
}
