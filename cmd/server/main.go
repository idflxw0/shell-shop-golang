package main

import (
	"log"
	"net/http"

	"github.com/idflxw0/shell-shop-golang/internal/config"
	"github.com/idflxw0/shell-shop-golang/internal/handler"
	"github.com/idflxw0/shell-shop-golang/internal/mail"
	"github.com/idflxw0/shell-shop-golang/internal/repository"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := repository.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	n, err := repository.MigrateEmbedded(db)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("migrations: %d applied", n)

	mailer, err := mail.New(cfg.MailProvider, cfg.SMTPAddr, cfg.MailFrom)
	if err != nil {
		log.Fatal(err)
	}

	users := repository.NewUserRepo(db)
	sessions := repository.NewSessionRepo(db)
	codes := repository.NewVerificationCodeRepo(db)

	authService := service.NewAuthService(users, sessions, codes, mailer)
	authHandler := handler.NewAuthHandler(authService)

	router := handler.NewRouter(authHandler)
	log.Printf("listening on %s", cfg.ListenAddr)
	log.Fatal(http.ListenAndServe(cfg.ListenAddr, router))
}
