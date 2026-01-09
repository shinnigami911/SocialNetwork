package main

import (
	"SOCIAL/internal/db"
	"SOCIAL/internal/env"
	"SOCIAL/internal/store"
	"database/sql"
	"log"
)

const version = "0.0.1"

func main() {

	cfg := config{
		addr: env.GetString("ADDR", ":3000"),
		db: dbConfig{
			//addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/social?sslmodel=disable"),
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/social?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env: env.GetString("env", "dev"),
	}
	log.Println(cfg.db.addr)
	log.Println(cfg.db.addr)
	dab, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime)
	if err != nil {
		log.Panic(err)
	}
	log.Println("DB connection defer")
	defer func(dab *sql.DB) {
		err := dab.Close()
		if err != nil {
			log.Panic(err)
		}
	}(dab)

	log.Println("DB connection is being established")
	storage := store.NewPostgresStorage(dab)
	app := &application{
		config: cfg,
		store:  storage,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
