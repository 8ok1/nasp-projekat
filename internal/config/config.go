package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

type CompactionParams struct {
	MinTables       int   `json:"min_tables"`
	BaseSizeBytes   int64 `json:"base_size_bytes"`
	LevelMultiplier int   `json:"level_multiplier"`
}

type Config struct {
	BlockSize          int              `json:"block_size"`       // bajtovi
	BlockCacheSize     int              `json:"block_cache_size"` // broj blokova
	LRUCacheSize       int              `json:"lru_cache_size"`   // broj unosa
	WALSegmentBlocks   int              `json:"wal_segment_blocks"`
	MemtableType       string           `json:"memtable_type"`
	MemtableMaxSize    int              `json:"memtable_max_size"` // broj elemenata
	MemtableCount      int              `json:"memtable_count"`
	SummarySparsity    int              `json:"summary_sparsity"`
	LSMMaxLevels       int              `json:"lsm_max_levels"`
	CompactionStrategy string           `json:"compaction_strategy"`
	CompactionParams   CompactionParams `json:"compaction_params"`
	BlobThreshold      int              `json:"blob_threshold"` // bajtovi
	RateLimitTokens    int              `json:"rate_limit_tokens"`
	RateLimitInterval  int              `json:"rate_limit_interval"` // sekunde
}

func Default() Config {
	return Config{
		BlockSize:          4096,
		BlockCacheSize:     1024,
		LRUCacheSize:       1000,
		WALSegmentBlocks:   16,
		MemtableType:       "skiplist",
		MemtableMaxSize:    1000,
		MemtableCount:      3,
		SummarySparsity:    5,
		LSMMaxLevels:       4,
		CompactionStrategy: "size_tiered",
		CompactionParams: CompactionParams{
			MinTables:       4,
			BaseSizeBytes:   4 << 20,
			LevelMultiplier: 10,
		},
		BlobThreshold:     1024,
		RateLimitTokens:   100,
		RateLimitInterval: 1,
	}
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("greska pri otvaranju: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	cfg := Default()
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("greska u parsiranju: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return Config{}, fmt.Errorf("visak sadrzaja na kraju: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("greska pri validaciji: %w", err)
	}
	return cfg, nil
}

func (cfg Config) Validate() error {
	var errs []error

	oneOf := func(name, value string, allowed ...string) {
		if !slices.Contains(allowed, value) {
			errs = append(errs, fmt.Errorf("%s: %q, dozvoljeno %v", name, value, allowed))
		}
	}
	atLeast := func(name string, value, min int64) {
		if value < min {
			errs = append(errs, fmt.Errorf("%s: %d, minimum je %d", name, value, min))
		}
	}

	if !slices.Contains([]int{4096, 8192, 16384}, cfg.BlockSize) {
		errs = append(errs, fmt.Errorf("block_size: %d, dozvoljeno 4096, 8192 ili 16384", cfg.BlockSize))
	}
	oneOf("memtable_type", cfg.MemtableType, "hashmap", "skiplist", "btree")
	oneOf("compaction_strategy", cfg.CompactionStrategy, "size_tiered", "leveled", "hybrid")

	atLeast("block_cache_size", int64(cfg.BlockCacheSize), 1)
	atLeast("lru_cache_size", int64(cfg.LRUCacheSize), 1)
	atLeast("wal_segment_blocks", int64(cfg.WALSegmentBlocks), 1)
	atLeast("memtable_max_size", int64(cfg.MemtableMaxSize), 1)
	atLeast("memtable_count", int64(cfg.MemtableCount), 1)
	atLeast("summary_sparsity", int64(cfg.SummarySparsity), 1)
	atLeast("lsm_max_levels", int64(cfg.LSMMaxLevels), 2)
	atLeast("compaction_params.min_tables", int64(cfg.CompactionParams.MinTables), 2)
	atLeast("compaction_params.base_size_bytes", cfg.CompactionParams.BaseSizeBytes, 1)
	atLeast("compaction_params.level_multiplier", int64(cfg.CompactionParams.LevelMultiplier), 2)
	atLeast("blob_threshold", int64(cfg.BlobThreshold), 1)
	atLeast("rate_limit_tokens", int64(cfg.RateLimitTokens), 1)
	atLeast("rate_limit_interval", int64(cfg.RateLimitInterval), 1)

	return errors.Join(errs...)
}
