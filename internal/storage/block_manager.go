package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
)

type BlockManager struct {
	blockSize int
	reads     atomic.Uint64
	writes    atomic.Uint64
}

func NewBlockManager(blockSize int) *BlockManager {
	return &BlockManager{blockSize: blockSize}
}

func (bm *BlockManager) BlockSize() int {
	return bm.blockSize
}

func (bm *BlockManager) Stats() (reads, writes uint64) {
	return bm.reads.Load(), bm.writes.Load()
}

func (bm *BlockManager) offset(blockIndex uint64) uint64 {
	return blockIndex * uint64(bm.blockSize)
}

func (bm *BlockManager) ReadBlock(path string, blockIndex uint64) (data []byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("neuspesno otvaranje %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	buffer := make([]byte, bm.blockSize)
	n, err := f.ReadAt(buffer, int64(bm.offset(blockIndex)))
	bm.reads.Add(1)

	if n == bm.blockSize {
		return buffer, nil
	}
	if errors.Is(err, io.EOF) && n > 0 {
		err = io.ErrUnexpectedEOF
	}
	return nil, fmt.Errorf("citanje bloka %d iz %s: %w", blockIndex, path, err)
}

func (bm *BlockManager) WriteBlock(path string, blockIndex uint64, data []byte) (err error) {
	if len(data) > bm.blockSize {
		return fmt.Errorf("podaci (%d B) su veci od bloka (%d B)", len(data), bm.blockSize)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("kreiranje foldera za %s: %w", path, err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("otvaranje %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	block := make([]byte, bm.blockSize)
	copy(block, data)

	if _, err := f.WriteAt(block, int64(bm.offset(blockIndex))); err != nil {
		return fmt.Errorf("upis bloka %d u %s: %w", blockIndex, path, err)
	}
	bm.writes.Add(1)
	return nil
}

func (bm *BlockManager) Sync(path string) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("otvaranje %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	return datasync(f)
}
