package inventory

import (
    "context"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
    FindAll() ([]Material, error)
}

type PostgresRepository struct{ DB *pgxpool.Pool }

func (p PostgresRepository) FindAll() ([]Material, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    rows, err := p.DB.Query(ctx, "SELECT code, name, stock FROM materials ORDER BY code")
    if err != nil {
        return nil, err
    }
    return pgx.CollectRows(rows, pgx.RowToStructByName[Material])
}
