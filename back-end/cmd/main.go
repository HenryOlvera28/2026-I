package main

import (
	"log"
	"net/http"
	"os"

	"github.com/bluecontor/test-2026-i/internal/data"
	httpapi "github.com/bluecontor/test-2026-i/internal/http"
)

func main() {
	s := data.InitSeed()
	api := httpapi.NewAPI(s)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	if err := http.ListenAndServe(":"+port, api.Router()); err != nil {
		log.Fatal(err)
	}
}
