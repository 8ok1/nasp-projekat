package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
)

type Segment struct {
	id       uint32
	path     string
	blockIdx int
	current  *Block
}

type Block struct {
	data []byte
	used int //koliko je prostora već zauzeto
}

type WAL struct {
	directory        string
	blockSize        int
	blocksPerSegment int
	menager          *BlockMenager

	segments      []*Segment
	activeSegment *Segment
	nextSegmentId uint32
	seqNum        atomic.Uint64     //globalni redni broj svake operacije, kad se pokrene recover preko njega vidi koja operacija je bila poslednja zapisana na disku
	segmentMaxSeq map[uint32]uint64 //za bezbedno brisanje segmenata, za svaki segment pogleda seqNum i vidi koji je najveci zapisan, kad budemo brisali segmente proverimo jel su upisani na disk

}

func NewWAL(dir string, blockSize, blocksPerSegment int) (*WAL, error) {
	if err := os.MkdirAll(dir, 0755); err != nil { //bezbedno kreira putanju ako je nema, a ignoriše poziv ako je već tu
		return nil, err
	}
	w := &WAL{
		directory:        dir,
		blockSize:        blockSize,
		blocksPerSegment: blocksPerSegment,
		menager:          NewBlockMenager(blockSize, 100),
		segmentMaxSeq:    make(map[uint32]uint64),
	}
	segments, err := w.scanSegment()
	if err != nil {
		return nil, err
	}
	if len(segments) == 0 {
		w.nextSegmentId = 1
		if err := w.newSegment(); err != nil {
			return nil, err
		}
	} else {
		w.segments = segments
		w.activeSegment = segments[len(segments)-1]
		w.nextSegmentId = w.activeSegment.id + 1
		w.activeSegment.blockIdx = 0
		w.activeSegment.current = &Block{data: make([]byte, w.blockSize)}
		return w, nil
	}
	return w, nil
}

func (w *WAL) NextSeqNum() uint64 { return w.seqNum.Add(1) }

func (w *WAL) Append(record *Record) error {
	record.SeqNum = w.NextSeqNum()

	data := record.Serialize()
	first := true

	for len(data) > 0 {
		segment := w.activeSegment
		block := segment.current
		remaining := w.blockSize - block.used

		if remaining <= FragmentMetadataSize { //pun block flushujemo
			block.padding(w.blockSize)
			if err := w.nextBlock(); err != nil {
				return err
			}
			continue
		}

		capacity := remaining - FragmentMetadataSize
		var t byte
		var chunk []byte

		if len(data) <= capacity {
			chunk = data
			if first {
				t = FULL
			} else {
				t = LAST
			}
		} else {
			chunk = data[:capacity]
			if first {
				t = FIRST
			} else {
				t = MIDDLE
			}
		}
		fr := Fragment{
			RecordType: t,
			Payload:    chunk,
		}
		block.write(fr.Serialize())

		data = data[len(chunk):]
		first = false
	}

	if err := w.flushBlock(); err != nil { //nakon last i full ostao je neupisan block
		return err
	}
	if record.SeqNum > w.segmentMaxSeq[w.activeSegment.id] {
		w.segmentMaxSeq[w.activeSegment.id] = record.SeqNum
	}
	return nil
}

func (b *Block) padding(blockSize int) {
	for i := b.used; i < blockSize; i++ {
		b.data[i] = 0
	}
	b.used = blockSize
}

func (w *WAL) nextBlock() error {
	seg := w.activeSegment
	if err := w.flushBlock(); err != nil {
		return err
	}
	if seg.blockIdx+1 == w.blocksPerSegment {
		return w.newSegment()
	}
	seg.blockIdx += 1
	seg.current = &Block{
		data: make([]byte, w.blockSize),
		used: 0,
	}
	return nil
}

func (w *WAL) flushBlock() error {
	seg := w.activeSegment
	err := w.menager.WriteBlock(seg.path, seg.blockIdx, seg.current.data)
	return err
}

func (b *Block) write(p []byte) {
	copy(b.data[b.used:], p)
	b.used += len(p)
}

func (w *WAL) newSegment() error {
	id := w.nextSegmentId
	if id < 1 || id > 9999 {
		return fmt.Errorf("segment id %d van dozvoljenog 4-cifrenog opsega (0001-9999)", id)
	}
	w.nextSegmentId++
	path := filepath.Join(w.directory, fmt.Sprintf("wal_%04d.log", id))

	new_seg := &Segment{
		id:       id,
		path:     path,
		blockIdx: 0,
		current:  &Block{data: make([]byte, w.blockSize), used: 0},
	}

	w.segments = append(w.segments, new_seg)
	w.activeSegment = new_seg
	w.segmentMaxSeq[id] = 0
	return nil
}

func (w *WAL) Close() error { return w.flushBlock() }

func (w *WAL) DeleteSegmentsUpTo(maxSeqNum uint64) error {

	var kept_seg []*Segment
	for _, seg := range w.segments {
		segMax := w.segmentMaxSeq[seg.id] //poslednje upisan record(seqnum) u segment
		if segMax <= maxSeqNum && seg != w.activeSegment {
			//w.menager.BP.removeFile(seg.path)
			if err := os.Remove(seg.path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			delete(w.segmentMaxSeq, seg.id)
			continue

		}
		kept_seg = append(kept_seg, seg)
	}
	w.segments = kept_seg
	return nil
}

func (w *WAL) Recover() ([]Record, error) {
	if len(w.segments) == 0 {
		return nil, nil
	}
	var records []Record
	var buf []byte

	assembling := false //govori da li si trenutno usred sklapanja jednog velikog zapisa iz više fragmenata, da ne dodje do greske, ako je neki ostecen frag

	var maxSeqNum uint64
	lastValidSeg := w.segments[0]
	lastValidBlockIdx := 0
	lastValidOffset := 0
	var lastValidBlockData []byte

	for _, segment := range w.segments {
		for i := 0; i < w.blocksPerSegment; i++ {
			block, err := w.menager.ReadBlock(segment.path, i)
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}

			offset := 0
			for offset < len(block) {
				frag, n, err := DecodeFragment(block[offset:])
				if err == io.EOF {
					break
				}
				if err != nil {
					// Ostecen ili prekinut fragment na kraju: odbaci ga i prekini sklapanje
					assembling = false
					buf = nil
					break
				}
				offset += n
				switch frag.RecordType {
				case FULL:
					assembling = false
					var r Record
					buf = nil
					if _, err := DeserializeRecord(frag.Payload); err != nil {
						continue
					}
					records = append(records, r)
					if r.SeqNum > maxSeqNum {
						maxSeqNum = r.SeqNum
					}
					if r.SeqNum > w.segmentMaxSeq[segment.id] {
						w.segmentMaxSeq[segment.id] = r.SeqNum
					}
					lastValidSeg = segment
					lastValidBlockIdx = i
					lastValidOffset = offset
					lastValidBlockData = block

				case FIRST:
					assembling = true
					buf = append([]byte{}, frag.Payload...)
				case MIDDLE:
					if assembling {
						buf = append(buf, frag.Payload...)
					}
				case LAST:
					if assembling {
						buf = append(buf, frag.Payload...)
						var r Record
						if _, err := DeserializeRecord(buf); err != nil {
							continue
						}
						records = append(records, r)
						if r.SeqNum > maxSeqNum {
							maxSeqNum = r.SeqNum
						}
						if r.SeqNum > w.segmentMaxSeq[segment.id] {
							w.segmentMaxSeq[segment.id] = r.SeqNum
						}
						lastValidSeg = segment
						lastValidBlockIdx = i
						lastValidOffset = offset
						lastValidBlockData = block

					}
					assembling = false
					buf = nil
				}

			}
		}

	}

	w.seqNum.Store(maxSeqNum)
	w.activeSegment = lastValidSeg
	w.activeSegment.blockIdx = lastValidBlockIdx

	if lastValidBlockData != nil { //blok nam je donekle popunjen moramo to vratiti
		for i := lastValidOffset; i < w.blockSize; i++ {
			lastValidBlockData[i] = 0 //padding
		}
		w.flushBlock()
		w.activeSegment.current = &Block{data: lastValidBlockData, used: lastValidOffset}
	} else {
		w.activeSegment.current = &Block{data: make([]byte, w.blockSize), used: 0}
	}

	return records, nil
}

func (w *WAL) scanSegment() ([]*Segment, error) {
	entries, err := os.ReadDir(w.directory)
	if err != nil {
		return nil, err
	}
	var segments []*Segment
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "wal_") || !strings.HasSuffix(name, ".log") {
			continue
		}

		var id uint32
		if _, err := fmt.Sscanf(name, "wal_%d.log", &id); err != nil {
			continue //ime nije segment
		}

		if name != fmt.Sprintf("wal_%04d.log", id) {
			continue
		}

		seg := &Segment{
			id:   id,
			path: filepath.Join(w.directory, name),
		}
		segments = append(segments, seg)
	}

	slices.SortFunc(segments, func(a, b *Segment) int {
		return cmp.Compare(a.id, b.id)
	})
	return segments, nil
}
