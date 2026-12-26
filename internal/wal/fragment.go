package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
)

const (
	FULL byte = iota + 1 //pocinjemo tipove od 1, tip 0 je padding
	FIRST
	MIDDLE
	LAST
)

const (
	FragmentCanary       uint64 = 0xDEADBEEFCAFEBABE
	FragmentHeaderSize          = 4 + 2 + 1                                // CRC32 + PayloadSize + RecordType = 7B
	FragmentTrailerSize         = 8                                        // Canary = 8B
	FragmentMetadataSize        = FragmentHeaderSize + FragmentTrailerSize // 15B
	FragmentTypeOffset          = 6
)

func CRC32(data []byte) uint32 {
	return crc32.ChecksumIEEE(data)
}

type Fragment struct {
	CRC32 uint32
	//payloadsize
	RecordType byte //6.bajt
	Payload    []byte
	Canary     uint64
}

func (f Fragment) Serialize() []byte {
	payloadLen := len(f.Payload)
	totalSize := FragmentMetadataSize + payloadLen
	buf := make([]byte, totalSize)

	binary.BigEndian.PutUint16(buf[4:6], uint16(payloadLen))
	buf[6] = f.RecordType
	copy(buf[7:7+payloadLen], f.Payload)

	// CRC se racuna nad [PayloadSize | RecordType | Payload]
	crc := CRC32(buf[4 : 7+payloadLen])
	binary.BigEndian.PutUint32(buf[0:4], crc)

	// Canary na samom kraju fragmenta
	binary.BigEndian.PutUint64(buf[7+payloadLen:], FragmentCanary)

	return buf
}

func DecodeFragment(buf []byte) (Fragment, int, error) {
	// Nema dovoljno mesta ni za zaglavlje+rep ili je Type == 0 (padding do kraja bloka)
	if len(buf) < FragmentMetadataSize || buf[FragmentTypeOffset] == 0 {
		return Fragment{}, 0, io.EOF
	}

	expectedCRC := binary.BigEndian.Uint32(buf[0:4])
	payloadSize := int(binary.BigEndian.Uint16(buf[4:6]))
	recType := buf[6]

	if recType != FULL && recType != FIRST && recType != MIDDLE && recType != LAST {
		return Fragment{}, 0, fmt.Errorf("invalid fragment type: %d", recType)
	}

	totalSize := FragmentMetadataSize + payloadSize
	if totalSize > len(buf) {
		return Fragment{}, 0, fmt.Errorf("corrupted fragment: exceeds block boundary")
	}

	canary := binary.BigEndian.Uint64(buf[totalSize-FragmentTrailerSize : totalSize])
	if canary != FragmentCanary {
		return Fragment{}, 0, fmt.Errorf("invalid fragment canary: got %x", canary)
	}

	actualCRC := CRC32(buf[4 : totalSize-FragmentTrailerSize])
	if actualCRC != expectedCRC {
		return Fragment{}, 0, fmt.Errorf("fragment CRC mismatch: expected %d, got %d", expectedCRC, actualCRC)
	}

	payload := make([]byte, payloadSize)
	copy(payload, buf[FragmentHeaderSize:FragmentHeaderSize+payloadSize])

	return Fragment{
		CRC32:      expectedCRC,
		RecordType: recType,
		Payload:    payload,
		Canary:     canary,
	}, totalSize, nil
}
