package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/BayardoZelaya/go-ecom-api/internal/adapters/postgresql/sqlc"
	"github.com/BayardoZelaya/go-ecom-api/internal/orders"
	"github.com/BayardoZelaya/go-ecom-api/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

type application struct {
	config config
	db     *pgx.Conn
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID) // important for rate limiting
	r.Use(middleware.RealIP)    // important for rate limiting and analytics + tracing
	r.Use(middleware.Logger)    // important for logging
	r.Use(middleware.Recoverer) //

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("All good."))
	})

	productService := products.NewService(repo.New(app.db))
	productHandler := products.NewHandler(productService)

	r.Get("/products", productHandler.ListProducts)
	r.Get("/products/{id}", productHandler.FindProductByID)
	r.Get("/products/name/{name}", productHandler.FindProductByName)
	r.Post("/products", productHandler.CreateProduct)

	ordersService := orders.NewService(repo.New(app.db), app.db)
	ordersHandler := orders.NewHandler(ordersService)

	r.Post("/orders", ordersHandler.PlaceOrder)

	return r
}

func (app *application) run(h http.Handler) error {

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Println("Server starting on", app.config.addr)

	return srv.ListenAndServe()

}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
