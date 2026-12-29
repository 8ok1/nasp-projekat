package main

type BNode struct {
	nodes    []*Node
	pointers []*BNode
	parent   *BNode
}
