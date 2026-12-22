package main

import (
	"log"
	"net/http"
	"os"

	"kamaz-parts/internal/database"
	"kamaz-parts/internal/handler"
	"kamaz-parts/internal/product"
	"kamaz-parts/internal/view"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	mux := http.NewServeMux()

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dsn := "postgres://" + dbUser + ":" + dbPassword + "@localhost:5432/kamaz_parts?sslmode=disable"
	db, err := database.NewPostgresDB(dsn)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()
	log.Println("Database connected successfully!")

	renderer, err := view.NewTemplateRenderer()
	if err != nil {
		log.Fatal(err)
	}

	repository := product.NewPostgresRepository(db)

	productHandler := handler.NewProductHandler(renderer, repository)
	homeHandler := handler.NewHomeHandler(renderer)
	catalogHandler := handler.NewCatalogHandler(renderer, repository)
	contactsHandler := handler.NewContactsHandler(renderer)

	mux.HandleFunc("GET /", homeHandler.Index)
	mux.HandleFunc("GET /catalog", catalogHandler.Index)
	mux.HandleFunc("GET /catalog/{id}", productHandler.Index)
	mux.HandleFunc("GET /contacts", contactsHandler.Index)

	fileServer := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("KAMAZ Parts server started on port %s", port)

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
