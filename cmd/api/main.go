package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/thekithz/golang-api-pre-test/docs"
	"github.com/thekithz/golang-api-pre-test/internal/migrations"
	producthttp "github.com/thekithz/golang-api-pre-test/internal/product/delivery/http"
	"github.com/thekithz/golang-api-pre-test/internal/product/repository/postgres"
	"github.com/thekithz/golang-api-pre-test/internal/product/usecase"
	"github.com/thekithz/golang-api-pre-test/pkg/database"
)

//	@title			Product API
//	@version		1.0
//	@description	Golang API pre-test
//	@BasePath		/
func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "migrate":
			cmdMigrate()
			return
		}
	}
	runServer()
}

func runServer() {
	cfg := loadConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	// Auto-migrate on start (idempotent). Keeps "start service" simple.
	if err := database.MigrateUp(ctx, pool, migrations.FS); err != nil {
		log.Fatalf("migrate up: %v", err)
	}

	repo := postgres.New(pool)
	uc := usecase.New(repo)
	h := producthttp.New(uc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	r.Get("/product", h.ListProducts)
	r.Post("/product", h.CreateProduct)
	r.Patch("/product/{id}", h.PatchProduct)

	// Swagger UI served at /api-docs (OpenAPI spec at /api-docs/openapi.yaml)
	r.Get("/api-docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api-docs/", http.StatusMovedPermanently)
	})
	r.Mount("/api-docs/", http.StripPrefix("/api-docs/", docs.Handler()))

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

type config struct {
	HTTPAddr string
	DBDSN    string
}

func loadConfig() config {
	return config{
		HTTPAddr: getenv("HTTP_ADDR", ":8080"),
		DBDSN:    getenv("DB_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable"),
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func cmdMigrate() {
	if len(os.Args) < 3 {
		log.Fatalf("usage: %s migrate up|down", os.Args[0])
	}
	action := os.Args[2]

	cfg := loadConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	switch action {
	case "up":
		if err := database.MigrateUp(ctx, pool, migrations.FS); err != nil {
			log.Fatalf("migrate up: %v", err)
		}
	case "down":
		if err := database.MigrateDown(ctx, pool, migrations.FS); err != nil {
			log.Fatalf("migrate down: %v", err)
		}
	default:
		log.Fatalf("unknown action: %s", action)
	}
	fmt.Println("ok")
}

