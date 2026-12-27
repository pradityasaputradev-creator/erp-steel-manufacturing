package main

import (
    "log"
    "net/http"

    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/inventory"
)

func main() {
    mux := http.NewServeMux()

    service := inventory.NewService(inventory.MemoryRepository{})
    inventory.NewHandler(service).Register(mux)

    log.Println("API jalan di http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}
