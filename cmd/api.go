package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
	"github.com/3idey/ecom/internal/orders"
	"github.com/3idey/ecom/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID) // rate limiting
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good"))
	})
	// products
	productService := products.NewService(repo.New(app.db))
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProducts)
	r.Get("/products/{id}", productHandler.FindProductByID)
	r.Post("/products", productHandler.AddProduct)
	r.Put("/products/{id}", productHandler.UpdateProduct)
	r.Delete("/products/{id}", productHandler.DeleteProduct)
	// orders
	orderHandler := orders.NewHandler(orders.NewService(repo.New(app.db), app.db))
	r.Get("/orders", orderHandler.ListOrders)
	r.Post("/order", orderHandler.PlaceOrder)
	r.Get("/orders/{id}", orderHandler.FindOrderByID)
	r.Delete("/orders/{id}", orderHandler.DeleteOrder)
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
	log.Printf("server is on addr %s", app.config.addr)

	return srv.ListenAndServe()
}

type application struct {
	config config
	db     *pgx.Conn
}
type config struct {
	addr string
	db   dbConfig
}
type dbConfig struct {
	dsn string
}
