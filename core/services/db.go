package services

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitDB() (err error) {
	DB, err = pgxpool.New(context.Background(), os.Getenv("PG_CONN_STRING"))
	slog.Info("Postgres pool aquired")
	return err
}
