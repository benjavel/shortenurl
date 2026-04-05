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

	var url string
	fmt.Print("Enter the URL you want to hash: ")
	fmt.Scanln(&url)

	maxCollisionRetries := 5

	var hash string

	for attempt := range maxCollisionRetries {
		hash = shortener.GenerateHash(url, attempt)
		exists, err := store.Exists(hash)
		if err != nil {
			fmt.Println("Error:", err)
			break
		}
		if !exists {
			break
		}
		// Hash exists — check if it points to the same URL (dedup)
		existing, err := store.Get(hash)
		if err == nil && existing == url {
			fmt.Println("Hash already exists. Reusing...")
			break // same URL, reuse the hash
		}

		fmt.Println("Collison with different URL exists. Retrying with salt...")
	}

	fmt.Println("Hash:", hash)

	store.Save(url, hash)
}
