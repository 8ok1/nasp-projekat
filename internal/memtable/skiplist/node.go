package main

import (
	"encoding/binary"
	"os"

	"github.com/8ok1/nasp-projekat/internal/wal"
)

type Node struct {
	entry wal.Record
	next  []*Node
}

// --------------------------------------------------------------------

func (node *Node) Serialize() []byte {
	b := make([]byte, 0)
	//key
	keyBytes := []byte(node.entry.Key)
	keyLen := len(node.entry.Key)
	keyLenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(keyLenBytes, uint32(keyLen))
	b = append(b, keyLenBytes...)
	b = append(b, keyBytes...)
	//value
	valueBytes := node.entry.Value
	valueLen := len(node.entry.Value)
	valueLenBytes := make([]byte, valueLen)
	binary.BigEndian.PutUint32(valueLenBytes, uint32(valueLen))
	b = append(b, valueLenBytes...)
	b = append(b, valueBytes...)

	return b
}

func (node *Node) Deserialize(file *os.File) error {
	//key
	keyLenBytes := make([]byte, 4)
	_, err := file.Read(keyLenBytes)
	if err != nil {
		return err
	}
	keyLen := binary.BigEndian.Uint32(keyLenBytes)
	keyBytes := make([]byte, keyLen)
	_, err = file.Read(keyBytes)
	if err != nil {
		return err
	}
	node.entry.Key = []byte(string(keyBytes))
	//value
	valueLenBytes := make([]byte, 4)
	_, err = file.Read(valueLenBytes)
	if err != nil {
		return err
	}
	valueLen := binary.BigEndian.Uint32(valueLenBytes)
	valueBytes := make([]byte, valueLen)
	_, err = file.Read(valueBytes)
	if err != nil {
		return err
	}
	node.entry.Key = valueBytes

	return nil
}
