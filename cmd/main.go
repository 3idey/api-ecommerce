package main

import (
	"log/slog"
	"os"
)

func main() {
	cfg := config{
		addr: ":8082",
		db:   dbConfig{},
	}
	api := application{
		config: cfg,
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) //more detailed logs
	slog.SetDefault(logger)
	if err := api.run(api.mount()); err != nil {
		slog.Error("server faild to start", "error", err)
		os.Exit(1)
	}
}
