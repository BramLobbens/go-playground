package hashtable

type HashTable struct {
	array []*bucket
}

// bucket is a linked list
type bucket struct {
	head *node
}

// node is a single node in the bucket linked list
type node struct {
	// to-do: add value field
	key  string
	next *node
}

func NewHashTable(arraySize int) *HashTable {
	h := &HashTable{
		array: make([]*bucket, arraySize),
	}
	// initialize buckets
	for i := range h.array {
		h.array[i] = &bucket{}
	}
	return h
}

func hash(key string, arraySize int) int {
	sum := 0
	for _, v := range key {
		sum += int(v)
	}
	return sum % arraySize
}

// Insert
func (h *HashTable) Insert(key string) {
	index := hash(key, len(h.array))
	h.array[index].insert(key)
}

// Delete

// Search
func (h *HashTable) Search(key string) (*node, bool) {
	// tmp - to-do: retrieve value associated with key and scan the bucket (linked list)
	index := hash(key, len(h.array))
	bucket := h.array[index]
	return bucket.head, true
}

// insert (bucket node)
func (b *bucket) insert(key string) {
	// to-do: check if node with key already exists
	b.head = &node{key: key}
}

// delete (bucket node)

// search (bucket node)
