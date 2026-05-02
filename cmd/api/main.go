package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// First app version, hardcoded
const version = "0.1.0"

// type config It's the main config structure. It shows all the basic config to setup the server
type config struct {
	port int
	env  string
}

// type application It's the principle structure to hold the dependencies for our http handlers
type application struct {
	config config
	logger *slog.Logger
}

func main() {
	// config struct instance
	var cfg config
	flag.IntVar(&cfg.port, "port", 4000, "API Server port")
	flag.StringVar(&cfg.env, "env", "development", "API environment (development|staging|production)")
	flag.Parse()
	// Initialize a new structured logger which writes log entries to the stdout (terminal output in this case)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// filling the app structure
	app := &application{
		config: cfg,
		logger: logger,
	}
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	logger.Info("starting server", "addr", srv.Addr, "env", cfg.env)
	err := srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}
