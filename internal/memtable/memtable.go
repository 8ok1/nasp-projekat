package memtable

import "github.com/8ok1/nasp-projekat/internal/wal"

type Memtable interface {
	Put(entry wal.Record) // Record se u memtable upisuje u obliku {key, value, ...}
	Get(key []byte, maxSeqNum uint64) wal.Record
	Delete(key []byte, seqNum uint64, timestamp int64) bool // novi seqNum i timestamp za operaciju logickog brisanja
	Iterator(maxSeqNum uint64) Iterator
	ByteSize()
	Count() uint64 // br elemenata trenutno upisanih u memtable
}

type Iterator interface {
	Entry() wal.Record
	Valid() bool // da li ej iterator trenutno na nekoj vrednosti tj. da li sme da se pozove Entry()
	Next()
}
