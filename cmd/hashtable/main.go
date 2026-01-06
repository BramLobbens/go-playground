package main

import (
	"fmt"

	"github.com/BramLobbens/go-playground/internal/hashtable"
)

func main() {
	vals := []string{"apple", "banana", "cherry", "date"}
	ht := hashtable.NewHashTable(len(vals))
	// for _, v := range vals {
	// 	ht.Insert(v)
	// }
	ht.Insert("foo")
	fmt.Print(ht)
}
