package main

import "slices"

type BTree struct {
	m    int
	head *BNode
}

func newBTree(m int) *BTree {
	return &BTree{
		m:    m,
		head: nil,
	}
}

func (bt *BTree) Add(key string, value []byte) {
	//uspesan search elementa
	res := bt.Search(key)
	if foundedNode, ok := res.(*Node); ok {
		foundedNode.value = value
		return
	}

	//ako stablo nema elemenata
	newNode := &Node{
		key:   key,
		value: value,
	}

	if bt.head == nil {
		bt.head = &BNode{
			nodes:    make([]*Node, 0),
			pointers: []*BNode{nil, nil},
			parent:   nil,
		}
		bt.head.nodes = append(bt.head.nodes, newNode)
		return
	}

	//trazeni element ne postoji u stablu
	currBNode := res.(*BNode)

	position := len(currBNode.nodes)
	for i, node := range currBNode.nodes {
		if newNode.key > node.key {
			continue
		} else if newNode.key < node.key {
			position = i
			break
		}
	}
	currBNode.nodes = slices.Insert(currBNode.nodes, position, newNode)
	currBNode.pointers = append(currBNode.pointers, nil)

	if len(currBNode.nodes) >= bt.m {
		bt.Balance(currBNode)
	}

}

func (bt *BTree) Balance(bNode *BNode) {
	middlePosition := len(bNode.nodes) / 2

	leftBNode := &BNode{
		nodes:    slices.Clone(bNode.nodes[:middlePosition]),
		pointers: slices.Clone(bNode.pointers[:middlePosition+1]),
		parent:   nil,
	}
	rightBNode := &BNode{
		nodes:    slices.Clone(bNode.nodes[middlePosition+1:]),
		pointers: slices.Clone(bNode.pointers[middlePosition+1:]),
		parent:   nil,
	}

	for _, node := range leftBNode.pointers {
		if node != nil {
			node.parent = leftBNode
		}
	}
	for _, node := range rightBNode.pointers {
		if node != nil {
			node.parent = rightBNode
		}
	}

	if bNode.parent == nil {
		var nodes []*Node
		nodes = append(nodes, bNode.nodes[middlePosition])
		var pointers []*BNode
		pointers = append(pointers, leftBNode)
		pointers = append(pointers, rightBNode)
		middleBNode := &BNode{
			nodes:    nodes,
			pointers: pointers,
			parent:   nil,
		}

		leftBNode.parent = middleBNode
		rightBNode.parent = middleBNode

		bt.head = middleBNode
	} else {
		position := len(bNode.parent.nodes)
		for i, node := range bNode.parent.nodes {
			if bNode.nodes[middlePosition].key > node.key {
				continue
			} else if bNode.nodes[middlePosition].key < node.key {
				position = i
				break
			}
		}
		bNode.parent.nodes = slices.Insert(bNode.parent.nodes, position, bNode.nodes[middlePosition])
		bNode.parent.pointers[position] = leftBNode
		bNode.parent.pointers = slices.Insert(bNode.parent.pointers, position+1, rightBNode)

		leftBNode.parent = bNode.parent
		rightBNode.parent = bNode.parent

		if len(bNode.parent.nodes) >= bt.m {
			bt.Balance(bNode.parent)
		}
	}

}

func (bt *BTree) Search(key string) any {
	currBNode := bt.head
	prevBNode := currBNode
	for currBNode != nil {
		prevBNode = currBNode
		for i, node := range currBNode.nodes {
			if key == node.key {
				return node
			} else if key > node.key && i == len(currBNode.nodes)-1 {
				currBNode = currBNode.pointers[i+1]
				break
			} else if key > node.key {
				continue
			} else if key < node.key {
				currBNode = currBNode.pointers[i]
				break
			}
		}
	}

	return prevBNode
}
