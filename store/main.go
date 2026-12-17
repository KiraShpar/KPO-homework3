package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"homework3/store/internal/handler"
	"homework3/store/internal/repository"
	"homework3/store/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite3", "store.db?_foreign_keys=on")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	repo, err := repository.NewSQLiteRepository(context.Background(), db)
	if err != nil {
		return err
	}
	facade := service.NewFacade(repo)

	server := http.Server{
		Addr:              ":8081",
		Handler:           handler.NewHandler(facade),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Store запускается на %s", server.Addr)
	return server.ListenAndServe()
}
