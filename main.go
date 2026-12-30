package main

import (
	"log"

	"project/internal/config"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal(err)
	}
	_ = cfg
}
