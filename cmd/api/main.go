package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"repo_pattern/internal/handlers"
	"repo_pattern/internal/repository"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	// Test ping biar yakin konek
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	productRepo := &repository.ProductRepository{DB: db}

	productsHandlers := &handlers.ProductHandler{Repo: productRepo}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /products", productsHandlers.GetAllProducts)
	mux.HandleFunc("POST /products", productsHandlers.CreateProduct)
	mux.HandleFunc("DELETE /products/delete/{id}", productsHandlers.DeleteProduct)
	mux.HandleFunc("GET /products/{id}", productsHandlers.GetProductById)
	mux.HandleFunc("PUT /products/update/{id}", productsHandlers.UpdateProduct)

	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Println("Error listening:", err.Error())
		return
	}
	fmt.Println("Serve Server on port 8080")
	http.Serve(listener, mux)

}
