package wal

import (
	"encoding/binary"
	"fmt"
)

const (
	FlagTombstone uint8 = 1 << 0
	FlagIsBlob    uint8 = 1 << 1
	FlagHasTTL    uint8 = 1 << 2

	RecordHeaderSize = 8 + 8 + 8 + 1 + 8 + 8 // 41 bajt
)

type Record struct {
	SeqNum    uint64
	Timestamp int64
	TTL       int64 //vreme isteka zapisa, 0 ako ne istice
	BitFlags  uint8 // 1<<0 za Tombstone, 1<<1 za IsBlob, 1<<2 za HasTTL
	Key       []byte
	Value     []byte
}

func (r Record) IsTombstone() bool { return r.BitFlags&FlagTombstone != 0 }
func (r Record) IsBlob() bool      { return r.BitFlags&FlagIsBlob != 0 }
func (r Record) HasTTL() bool      { return r.BitFlags&FlagHasTTL != 0 }

func (r Record) IsEmpty() bool {
	return r.SeqNum == 0 &&
		r.Timestamp == 0 &&
		r.TTL == 0 &&
		r.BitFlags == 0 &&
		len(r.Key) == 0 &&
		len(r.Value) == 0
}

func (r Record) Serialize() []byte {
	keyLen := len(r.Key)
	valLen := len(r.Value)
	buf := make([]byte, RecordHeaderSize+keyLen+valLen)

	binary.BigEndian.PutUint64(buf[0:8], r.SeqNum)
	binary.BigEndian.PutUint64(buf[8:16], uint64(r.Timestamp))
	binary.BigEndian.PutUint64(buf[16:24], uint64(r.TTL))
	buf[24] = r.BitFlags
	binary.BigEndian.PutUint64(buf[25:33], uint64(keyLen))
	binary.BigEndian.PutUint64(buf[33:41], uint64(valLen))

	copy(buf[41:41+keyLen], r.Key)
	copy(buf[41+keyLen:], r.Value)

	return buf
}

func DeserializeRecord(data []byte) (Record, error) {
	if len(data) < RecordHeaderSize {
		return Record{}, fmt.Errorf("record too short: %d bytes", len(data))
	}

	seqNum := binary.BigEndian.Uint64(data[0:8])
	timestamp := int64(binary.BigEndian.Uint64(data[8:16]))
	ttl := int64(binary.BigEndian.Uint64(data[16:24]))
	bitFlags := data[24]
	keySize := binary.BigEndian.Uint64(data[25:33])
	valueSize := binary.BigEndian.Uint64(data[33:41])

	if uint64(len(data)) != uint64(RecordHeaderSize)+keySize+valueSize {
		return Record{}, fmt.Errorf("record length mismatch")
	}

	key := make([]byte, keySize)
	copy(key, data[41:41+keySize])

	value := make([]byte, valueSize)
	copy(value, data[41+keySize:])

	return Record{
		SeqNum:    seqNum,
		Timestamp: timestamp,
		TTL:       ttl,
		BitFlags:  bitFlags,
		Key:       key,
		Value:     value,
	}, nil
}
