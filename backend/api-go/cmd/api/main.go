package main

import (
    "context"
    "log"
    "net/http"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/auth"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/bom"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/inventory"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/workorder"
)

func cors(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
        w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func main() {
    db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    mux := http.NewServeMux()
    auth.Register(mux, db)
    workorder.Register(mux, db)
    bom.Register(mux, db)
    inventory.NewHandler(inventory.NewService(inventory.PostgresRepository{DB: db})).Register(mux)

    log.Println("API dengan login jalan di http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", cors(auth.Require(db, mux))))
}
