package memtable

type Memtable interface {
	Put(entry Entry) bool
	Get(key []byte, maxSeqNum uint64) Entry
	Delete(key []byte, seqNum uint64, timestamp int64) bool // novi seqNum i timestamp za operaciju logickog brisanja
	Iterator(maxSeqNum uint64) Iterator
	ByteSize()
	Count() uint64 // br elemenata trenutno upisanih u memtable
}

type Iterator interface {
	Entry() Entry
	Valid() bool // da li ej iterator trenutno na nekoj vrednosti tj. da li sme da se pozove Entry()
	Next()
}

type Entry struct {
}
