
package main

import (
	"log"

	"github.com/mo7mead/gosocial/internal/db"
	"github.com/mo7mead/gosocial/internal/env"
	"github.com/mo7mead/gosocial/internal/store"
)


const version = "0.0.1"

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@127.0.0.1:5432/social?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env: env.GetString("ENV", "development"),
	}

	log.Printf("Connecting to database...")

	// Temporary debugging: remove after resolving the connection issue.
	log.Printf("DB_ADDR: %s", cfg.db.addr)

	database, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		log.Panic(err)
	}
	defer database.Close()

	log.Println("Database connection pool established")

	storage := store.NewStorage(database)

	app := &application{
		config: cfg,
		store:  storage,
	}

	mux := app.Mount()

	log.Fatal(app.run(mux))
}
