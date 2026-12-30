package main

import (
	"fmt"
	"log"
	"project/internal/config"
	"project/internal/storage"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal(err)
	}
	_ = cfg

	bm := storage.NewBlockManager(cfg.BlockSize)

	if err := bm.WriteBlock("data/test.db", 0, []byte("zdravo")); err != nil {
		log.Fatal(err)
	}
	if err := bm.Sync("data/test.db"); err != nil {
		log.Fatal(err)
	}
	block, err := bm.ReadBlock("data/test.db", 0) // uvek tačno BlockSize bajtova
	fmt.Println(block, err)
}
