// Command server runs the HTTP API, or one of its maintenance subcommands:
//
//	server        start the API and the SSH servers
//	server seed   create the administrator account and the demo products
package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/config"
	"github.com/idflxw0/shell-shop-golang/internal/handler"
	"github.com/idflxw0/shell-shop-golang/internal/mail"
	"github.com/idflxw0/shell-shop-golang/internal/payment"
	"github.com/idflxw0/shell-shop-golang/internal/repository"
	"github.com/idflxw0/shell-shop-golang/internal/service"
	sshhost "github.com/idflxw0/shell-shop-golang/internal/ssh"
)

// services groups the use cases the commands need.
type services struct {
	auth       *service.AuthService
	catalog    *service.CatalogService
	cart       *service.CartService
	orders     *service.OrderService
	orderAdmin *service.OrderAdminService
	userAdmin  *service.UserAdminService
}

func main() {
	flag.Parse()

	cfg, db := bootstrap()
	defer db.Close()

	mailer, err := mail.New(cfg.MailProvider, cfg.SMTPAddr, cfg.MailFrom)
	if err != nil {
		log.Fatal(err)
	}

	gateway, err := payment.New(cfg.PaymentProvider, cfg.StripeSecretKey)
	if err != nil {
		log.Fatal(err)
	}

	users := repository.NewUserRepo(db)
	products := repository.NewProductRepo(db)
	carts := repository.NewCartRepo(db)
	orders := repository.NewOrderRepo(db)
	svc := services{
		auth: service.NewAuthService(
			users,
			repository.NewSessionRepo(db),
			repository.NewVerificationCodeRepo(db),
			mailer,
		),
		catalog:    service.NewCatalogService(products),
		cart:       service.NewCartService(carts),
		orders:     service.NewOrderService(orders, carts, repository.NewTransactor(db), gateway),
		orderAdmin: service.NewOrderAdminService(orders, users, products),
		userAdmin:  service.NewUserAdminService(users),
	}

	switch flag.Arg(0) {
	case "":
		serve(cfg, svc)
	case "seed":
		seed(cfg, svc)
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
func serve(cfg config.Config, svc services) {
	router := handler.NewRouter(
		handler.NewAuthHandler(svc.auth),
		handler.NewCatalogHandler(svc.catalog),
		handler.NewCartHandler(svc.cart),
		handler.NewOrderHandler(svc.orders, svc.orderAdmin),
		handler.NewUserAdminHandler(svc.userAdmin),
	)

	// Both TUIs are also served over SSH; they call this same API.
	stopSSH, err := sshhost.Start(sshhost.Options{
		ClientAddr: cfg.SSHClientAddr, AdminAddr: cfg.SSHAdminAddr, HostKeyPath: cfg.SSHHostKey, APIURL: sshhost.APIURL(cfg.ListenAddr),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer stopSSH()

	log.Printf("listening on %s", cfg.ListenAddr)
	// The timeouts drop clients that send their request too slowly.
	server := &http.Server{
		Addr: cfg.ListenAddr, Handler: router,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

// seed creates (or refreshes) the administrator from ADMIN_EMAIL and ADMIN_PASSWORD,
// then adds the demo products that are missing. It is safe to run many times.
func seed(cfg config.Config, svc services) {
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		log.Fatal("seed: ADMIN_EMAIL and ADMIN_PASSWORD must be set")
	}

	admin, err := svc.auth.EnsureAdmin(context.Background(), cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Printf("seed: administrator %s is ready (id %d)", admin.Email, admin.ID)

	created, err := svc.catalog.SeedSamples(context.Background())
	if err != nil {
		log.Fatalf("seed: products: %v", err)
	}
	log.Printf("seed: %d demo products created", created)
}
