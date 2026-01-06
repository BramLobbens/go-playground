package hashtable

type HashTable struct {
	array []*bucket // alternatively can be an array of *node directly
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
	// to-do: handle resizing
	if _, ok := h.Search(key); ok {
		return
	}
	index := hash(key, len(h.array))
	h.array[index].insert(key)
}

// Delete

// Search
func (h *HashTable) Search(key string) (*node, bool) {
	index := hash(key, len(h.array))
	bucket := h.array[index]
	return bucket.search(key)
}

// insert (bucket node)
func (b *bucket) insert(key string) {
	newNode := &node{key: key}
	newNode.next = b.head
	b.head = newNode
}

// delete (bucket node)

// search / scan (bucket node)
func (b *bucket) search(key string) (*node, bool) {
	// collision handling by walking the linked list
	for current := b.head; current != nil; current = current.next {
		if current.key == key {
			return current, true
		}
	}
	return nil, false
}
