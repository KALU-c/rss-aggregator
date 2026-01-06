package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hello World!")

	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	portString := os.Getenv("PORT")

	r := chi.NewRouter()

	
	v1Router := chi.NewRouter()
	v1Router.Use(middleware.Logger)
	r.Mount("/v1", v1Router)

	v1Router.Get("/", func (w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome"))
	})

	v1Router.Get("/health", handlerReadiness)
	v1Router.Get("/error", handlerErr)

	log.Printf("Server running on port %v", portString)
	http.ListenAndServe(":"+portString, r)
}