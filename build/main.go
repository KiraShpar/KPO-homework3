package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"homework3/build/internal/client"
	"homework3/build/internal/handler"
	"homework3/build/internal/repository"
	"homework3/build/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite3", "build.db")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo, err := repository.NewSQLiteRepository(context.Background(), db)
	if err != nil {
		return err
	}
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8081"
	}
	artifacts := client.NewClient(storeURL, &http.Client{Timeout: 5 * time.Second})
	facade := service.NewFacade(artifacts, repo)

	server := http.Server{
		Addr:              ":8082",
		Handler:           handler.NewHandler(facade),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Build запускается на %s", server.Addr)
	return server.ListenAndServe()
}
