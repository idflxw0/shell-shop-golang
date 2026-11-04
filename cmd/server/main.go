package main

import (
	"fmt"
	"log"
	"os"

	"github.com/idflxw0/shell-shop-golang/internal/config"
	"github.com/idflxw0/shell-shop-golang/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	n, err := store.Migrate(db, os.DirFS("tmp-migrations"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("migrations applied: ", n)
}
