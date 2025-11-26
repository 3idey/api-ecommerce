package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/3idey/ecom/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":8081",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING",
				"host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}
	//logger

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) //more detailed logs
	slog.SetDefault(logger)

	//database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	logger.Info("Connected to db", "dsn", cfg.db.dsn)
	api := application{
		config: cfg,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("server faild to start", "error", err)
		os.Exit(1)
	}
}
