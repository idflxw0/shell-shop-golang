package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/idflxw0/shell-shop-golang/internal/api"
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

	n, err := store.MigrateEmbedded(db)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("migrations applied: ", n)

	router := api.NewRouter()
	log.Printf("listening on %s", cfg.ListenAddr)
	log.Fatal(http.ListenAndServe(cfg.ListenAddr, router))
}
