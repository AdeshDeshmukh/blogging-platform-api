package main

import (
	"blogging-platform-api/handlers"
	"blogging-platform-api/middleware"
	"blogging-platform-api/repository"
	"log"
	"net/http"
)

func main() {
	repo := repository.NewMemoryRepository()
	postHandler := handlers.NewPostHandler(repo)

	mux := http.NewServeMux()
	mux.Handle("/posts", postHandler)
	mux.Handle("/posts/", postHandler)

	handler := middleware.Logging(mux)

	addr := ":8080"
	log.Printf("Starting server on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
