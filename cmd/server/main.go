package main

import (
	"fmt"
	"log"

	"github.com/benjavel/shortenurl/config"
	"github.com/benjavel/shortenurl/internal/shortener"
	"github.com/benjavel/shortenurl/internal/store"
	//"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.Load()

	store, err := store.NewPostgresStore(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer store.Close()

	// migrations/schema setup
	if err := store.InitSchema(); err != nil {
		log.Fatalf("failed to init schema: %v", err)
	}

	var url string
	fmt.Print("Enter the URL you want to hash: ")
	fmt.Scanln(&url)

	hash, err := shortener.GenerateHash(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Hash:", hash)

	store.Save(url, hash)
}
