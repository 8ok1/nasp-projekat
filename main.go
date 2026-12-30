package main

import (
	"fmt"
	"log"
	"os"

	"project/internal/config"
	"project/internal/storage"
)

const (
	path  = "data/test.db"
	count = 100
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal(err)
	}
	_ = os.Remove(path) // cist pocetak

	bm := storage.NewBlockManager(cfg.BlockSize, cfg.BlockCacheSize)

	for i := range uint64(count) {
		if err := bm.WriteBlock(path, i, []byte(fmt.Sprintf("blok %d", i))); err != nil {
			log.Fatal(err)
		}
	}
	if err := bm.Sync(path); err != nil {
		log.Fatal(err)
	}

	readAll(bm)
	first, _ := bm.Stats()
	readAll(bm)
	second, writes := bm.Stats()

	fmt.Println("upisa na disk:", writes)
	fmt.Println("citanja sa diska u prvom prolazu:", first)
	fmt.Println("citanja sa diska u drugom prolazu:", second-first)

	// izbacivanje: kes od 2 bloka
	small := storage.NewBlockManager(cfg.BlockSize, 2)
	read(small, 0)
	read(small, 1)
	read(small, 0) // 1 postaje najstariji
	read(small, 2) // izbacuje 1
	before, _ := small.Stats()
	read(small, 0) // jos u kesu
	afterHit, _ := small.Stats()
	read(small, 1) // izbacen, ide na disk
	afterMiss, _ := small.Stats()

	fmt.Println("blok 0, citanja sa diska:", afterHit-before)
	fmt.Println("blok 1, citanja sa diska:", afterMiss-afterHit)
}

func readAll(bm *storage.BlockManager) {
	for i := range uint64(count) {
		read(bm, i)
	}
}

func read(bm *storage.BlockManager, i uint64) {
	if _, err := bm.ReadBlock(path, i); err != nil {
		log.Fatal(err)
	}
}
