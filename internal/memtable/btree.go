package memtable

import (
	"bytes"
	"slices"

	"github.com/8ok1/nasp-projekat/internal/wal"
)

type BNode struct {
	nodes    []*wal.Record // Node za btree je sam Record
	pointers []*BNode
	parent   *BNode
}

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

func (bt *BTree) Put(entry wal.Record) {
	if bt.head == nil {
		bt.head = &BNode{
			nodes:    make([]*wal.Record, 0),
			pointers: []*BNode{nil, nil},
			parent:   nil,
		}
		bt.head.nodes = append(bt.head.nodes, &entry)
		return
	}

	currBNode := bt.head // uvek pocinjemo od korena

	position := len(currBNode.nodes)
	for i, node := range currBNode.nodes {
		if bytes.Compare(entry.Key, node.Key) == 1 {
			continue
		} else if bytes.Compare(entry.Key, node.Key) == -1 {
			position = i
			break
		}
	}
	currBNode.nodes = slices.Insert(currBNode.nodes, position, &entry)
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
		var nodes []*wal.Record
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
			if bytes.Compare(bNode.nodes[middlePosition].Key, node.Key) == 1 {
				continue
			} else if bytes.Compare(bNode.nodes[middlePosition].Key, node.Key) == -1 {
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

func (bt *BTree) Get(key []byte, maxSeqNum uint64) wal.Record {
	var records []wal.Record

	currBNode := bt.head

	for currBNode != nil {
		for i, node := range currBNode.nodes {
			if bytes.Compare(key, node.Key) == 0 && node.SeqNum <= maxSeqNum {
				records = append(records, *node)
			} else if bytes.Compare(key, node.Key) == 1 && i == len(currBNode.nodes)-1 {
				currBNode = currBNode.pointers[i+1]
				break
			} else if bytes.Compare(key, node.Key) == 1 {
				continue
			} else if bytes.Compare(key, node.Key) == -1 {
				currBNode = currBNode.pointers[i]
				break
			}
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

func (bt *BTree) Delete(key []byte, seqNum uint64, timestamp int64) bool {
	latestRec := bt.Get(key, seqNum-1)
	if latestRec.IsEmpty() {
		return false
	}

	deletedRec := wal.Record{SeqNum: seqNum, Timestamp: timestamp, TTL: latestRec.TTL,
		BitFlags: wal.FlagTombstone, Key: latestRec.Key, Value: latestRec.Value}

	bt.Put(deletedRec)
	return true
}
