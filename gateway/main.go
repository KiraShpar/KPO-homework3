package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"homework3/gateway/internal/client"
	"homework3/gateway/internal/handler"
	"homework3/gateway/internal/service"
)

func serviceURL(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return strings.TrimRight(value, "/")
	}
	return fallback
}

func main() {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	store := &client.Store{URL: serviceURL("STORE_URL", "http://localhost:8081"), HTTP: httpClient}
	build := &client.Build{URL: serviceURL("BUILD_URL", "http://localhost:8082"), HTTP: httpClient}
	facade := service.NewFacade(store, build)
	server := http.Server{Addr: ":8080", Handler: handler.NewHandler(facade), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Printf("Gateway запускается на %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
