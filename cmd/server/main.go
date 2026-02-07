package main

import (
	"URLShort/internal/handlers"
	"URLShort/internal/storage"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Println("Базы нет")
		panic(err)
	}

	store := storage.NewSQLiteStorage(db)
	if err := store.InitDB(); err != nil {
		log.Println("И похоже не будет")
		log.Fatal("Failed to init DB:", err)
	}

	handler := handlers.NewShortenerHandler(store)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /shorten", handler.CreateShortURL)
	mux.HandleFunc("GET /{id}", handler.GetURL)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
