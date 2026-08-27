package main

import (
	"log"
	"net/http"
	"os"

	"heritage-field-briefing/internal/api"
	"heritage-field-briefing/internal/field"
)

func main() {
	address := os.Getenv("FIELD_BRIEF_ADDR")
	if address == "" {
		address = "127.0.0.1:18090"
	}
	service := field.NewService()
	service.SeedDemo()
	server := api.New(service)
	log.Printf("heritage field briefing listening on %s", address)
	if err := http.ListenAndServe(address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
