package main

import (
	"log"
	"net/http"
	"os"

	"kamaz-parts/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	homeHandler := handler.NewHomeHandler()

	mux.HandleFunc("GET /", homeHandler.Index)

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
