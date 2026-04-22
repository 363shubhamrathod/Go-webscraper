package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")

	postString := os.Getenv("PORT")

	if postString == "" {
		log.Fatal("port not found")
	}

	router := chi.NewRouter()

	sev := &http.Server{
		Handler: router,
		Addr:    ":" + postString,
	}
	log.Printf("server is starting at port %v", postString)
	err := sev.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}
}
