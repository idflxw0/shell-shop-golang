// Command server runs the HTTP API, or one of its maintenance subcommands:
//
//	server        start the API
//	server seed   create the administrator account and the demo products
package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"

	"github.com/idflxw0/shell-shop-golang/internal/config"
	"github.com/idflxw0/shell-shop-golang/internal/handler"
	"github.com/idflxw0/shell-shop-golang/internal/mail"
	"github.com/idflxw0/shell-shop-golang/internal/repository"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

func main() {
	flag.Parse()

	cfg, db := bootstrap()
	defer db.Close()

	mailer, err := mail.New(cfg.MailProvider, cfg.SMTPAddr, cfg.MailFrom)
	if err != nil {
		log.Fatal(err)
	}

	users := repository.NewUserRepo(db)
	sessions := repository.NewSessionRepo(db)
	codes := repository.NewVerificationCodeRepo(db)
	authService := service.NewAuthService(users, sessions, codes, mailer)
	catalogService := service.NewCatalogService(repository.NewProductRepo(db))
	cartService := service.NewCartService(repository.NewCartRepo(db))

	switch flag.Arg(0) {
	case "":
		serve(cfg, authService, catalogService, cartService)
	case "seed":
		seed(cfg, authService, catalogService)
	default:
		log.Fatalf("unknown command %q (expected: seed)", flag.Arg(0))
	}
}

// bootstrap loads the configuration, connects to the database and applies the
// migrations. The server and the maintenance subcommands all start from here.
func bootstrap() (config.Config, *sql.DB) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := repository.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	n, err := repository.MigrateEmbedded(db)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("migrations: %d applied", n)

	return cfg, db
}

// serve starts the HTTP API and blocks.
func serve(cfg config.Config, authService *service.AuthService, catalog *service.CatalogService, cart *service.CartService) {
	router := handler.NewRouter(
		handler.NewAuthHandler(authService),
		handler.NewCatalogHandler(catalog),
		handler.NewCartHandler(cart),
	)
	log.Printf("listening on %s", cfg.ListenAddr)
	log.Fatal(http.ListenAndServe(cfg.ListenAddr, router))
}

// seed creates (or refreshes) the administrator from ADMIN_EMAIL and ADMIN_PASSWORD,
// then adds the demo products that are missing. It is safe to run many times.
func seed(cfg config.Config, authService *service.AuthService, catalog *service.CatalogService) {
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		log.Fatal("seed: ADMIN_EMAIL and ADMIN_PASSWORD must be set")
	}

	admin, err := authService.EnsureAdmin(context.Background(), cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Printf("seed: administrator %s is ready (id %d)", admin.Email, admin.ID)

	created, err := catalog.SeedSamples(context.Background())
	if err != nil {
		log.Fatalf("seed: products: %v", err)
	}
	log.Printf("seed: %d demo products created", created)
}
