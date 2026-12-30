package main

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"os"

	"github.com/8ok1/nasp-projekat/internal/wal"
)

type SkipList struct {
	maxHeight int
	head      *Node // ima pokazivace na prvi node svakog nivoa
}

func NewSkipList(maxHeight int) *SkipList {
	headNode := &Node{
		// entry dobija nulte vrednosti po defaultu
		next: make([]*Node, maxHeight), // inicijalni nil pokazivaci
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

func (s *SkipList) Get(key []byte, maxSeqNum uint64) wal.Record {
	var records []wal.Record

	currNode := s.head
	currLevel := s.maxHeight - 1

	for !(currLevel < 0) {
		nextNode := currNode.next[currLevel]

		if nextNode == nil || bytes.Compare(nextNode.entry.Key, key) == 1 { // entry.Key > target
			currLevel--
			if currLevel < 0 {
				break
			}
		} else if bytes.Compare(nextNode.entry.Key, key) == -1 { // entry.Key < target
			currNode = nextNode
		} else if bytes.Compare(nextNode.entry.Key, key) == 0 && nextNode.entry.SeqNum <= maxSeqNum {
			records = append(records, nextNode.entry)
		}

	}

	founded := len(records)
	if founded > 0 {
		maxSeq := records[0].SeqNum
		latestRec := records[0]
		for i := 1; i < founded; i++ {
			if records[i].SeqNum > maxSeq {
				maxSeq = records[i].SeqNum
				latestRec = records[i]
			}
		}
		return latestRec
	}

	return wal.Record{}
}

func (s *SkipList) Put(entry wal.Record) {
	randomNumber := s.roll()
	if randomNumber == 0 {
		randomNumber = 1
	}

	newNode := &Node{
		entry: entry,
		next:  make([]*Node, randomNumber),
	}

	headNode := s.head

	for i := 0; i < randomNumber; i++ {
		loop := true
		prevNode := headNode
		currNode := headNode.next[i]
		for loop {
			if currNode == nil || bytes.Compare(currNode.entry.Key, newNode.entry.Key) != -1 { // ako je sledeci veci ili jednak, dodajemo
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

func (s *SkipList) Delete(key []byte, seqNum uint64, timestamp int64) bool {
	latestRec := s.Get(key, seqNum-1)
	if latestRec.IsEmpty() {
		return false
	}

	deletedRec := wal.Record{SeqNum: seqNum, Timestamp: timestamp, TTL: latestRec.TTL,
		BitFlags: wal.FlagTombstone, Key: latestRec.Key, Value: latestRec.Value}

	s.Put(deletedRec)
	return true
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
