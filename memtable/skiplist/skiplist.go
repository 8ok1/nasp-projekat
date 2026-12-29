package main

import (
	"encoding/binary"
	"math/rand"
	"os"
)

type SkipList struct {
	maxHeight int
	head      *Node // ima pokazivace na prvi node svakog nivoa
}

func NewSkipList(maxHeight int) *SkipList {
	headNode := &Node{
		key:   "head",
		value: nil,
		next:  make([]*Node, maxHeight),
	}
	return &SkipList{
		head:      headNode,
		maxHeight: maxHeight,
	}
}

func (s *SkipList) roll() int {
	level := 0

	for ; rand.Int31n(2) == 1; level++ {
		if level >= s.maxHeight {
			return level
		}
	}
	return level
}

func (s *SkipList) Search(target string) bool {
	founded := false
	currNode := s.head
	currLevel := s.maxHeight - 1

	for !founded {
		nextNode := currNode.next[currLevel]

		if nextNode == nil || nextNode.key > target {
			currLevel--
			if currLevel < 0 {
				break
			}
		} else if nextNode.key < target {
			currNode = nextNode
		} else {
			founded = true
		}

	}

	return founded
}

func (s *SkipList) Add(key string, value []byte) {
	randomNumber := s.roll()
	if randomNumber == 0 {
		randomNumber = 1
	}

	newNode := &Node{
		key:   key,
		value: value,
		next:  make([]*Node, randomNumber),
	}

	headNode := s.head

	for i := 0; i < randomNumber; i++ {
		loop := true
		prevNode := headNode
		currNode := headNode.next[i]
		for loop {
			if currNode == nil || currNode.key > key {
				newNode.next[i] = currNode
				prevNode.next[i] = newNode

				loop = false
			} else {
				prevNode = currNode
				currNode = currNode.next[i]
			}
		}
	}
}

func (s *SkipList) Delete(target string) {
	finished := false
	currNode := s.head
	currLevel := s.maxHeight - 1

	for !finished {
		nextNode := currNode.next[currLevel]

		if nextNode == nil || nextNode.key > target {
			currLevel--
			if currLevel < 0 {
				break
			}
		} else if nextNode.key < target {
			currNode = nextNode
		} else {
			nextnextNode := nextNode.next[currLevel]
			currNode.next[currLevel] = nextnextNode
			currLevel--
			if currLevel < 0 {
				finished = true
			}
		}

	}
}

// -------------------------------------------------------------

func (s *SkipList) Serialize() []byte {
	b := make([]byte, 0)
	head := s.head

	//max height
	maxBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(maxBytes, uint64(s.maxHeight))
	b = append(b, maxBytes...)
	//nodes
	for i := 0; i < s.maxHeight; i++ {
		nextNode := head.next[i]

		for nextNode != nil {
			b = append(b, nextNode.Serialize()...)
			nextNode = nextNode.next[i]
		}
		//byte for checking if it was last on that level
		b = append(b, 1) // size 1 byte
	}

	return b
}

func (s *SkipList) Deserialize(file *os.File) error {
	//max height
	maxBytes := make([]byte, 8)
	_, err := file.Read(maxBytes)
	if err != nil {
		return err
	}
	s.maxHeight = int(binary.BigEndian.Uint64(maxBytes))
	//nodes
	//headNode := &Node{
	//	key:   "head",
	//	value: nil,
	//	next:  make([]*Node, s.maxHeight),
	//}
	for i := 0; i < s.maxHeight; i++ {
		nextNode := &Node{
			key:   "nil",
			value: nil,
			next:  make([]*Node, s.maxHeight),
		}
		err = nextNode.Deserialize(file)
		if err != nil {
			return err
		}
		//...
	}

	return nil
}
