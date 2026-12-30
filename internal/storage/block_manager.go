package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

type BlockManager struct {
	blockSize int
	reads     atomic.Uint64
	writes    atomic.Uint64

	mu    sync.Mutex
	cache *blockCache
}

func NewBlockManager(blockSize, cacheSize int) *BlockManager {
	return &BlockManager{blockSize: blockSize, cache: newBlockCache(cacheSize)}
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

func (bm *BlockManager) ReadBlock(path string, blockIdx uint64) (data []byte, err error) {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	key := blockKey{path, blockIdx}
	if cached, ok := bm.cache.get(key); ok {
		return cached, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("otvaranje %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, bm.blockSize)
	n, err := f.ReadAt(buf, int64(bm.offset(blockIdx)))
	bm.reads.Add(1)

	if n == bm.blockSize {
		bm.cache.put(key, buf)
		return buf, nil
	}
	if errors.Is(err, io.EOF) && n > 0 {
		err = io.ErrUnexpectedEOF
	}
	return nil, fmt.Errorf("citanje bloka %d iz %s: %w", blockIdx, path, err)
}

func (bm *BlockManager) WriteBlock(path string, blockIndex uint64, data []byte) (err error) {
	if len(data) > bm.blockSize {
		return fmt.Errorf("podaci (%d B) su veci od bloka (%d B)", len(data), bm.blockSize)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("kreiranje foldera za %s: %w", path, err)
	}

	bm.mu.Lock()
	defer bm.mu.Unlock()

	key := blockKey{path, blockIndex}
	// ako upis ne uspe, stanje na disku je nepoznato
	defer func() {
		if err != nil {
			bm.cache.remove(key)
		}
	}()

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

	//write-through
	if bm.cache.contains(key) {
		bm.cache.put(key, block)
	}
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
