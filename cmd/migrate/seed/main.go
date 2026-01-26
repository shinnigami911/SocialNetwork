package main

import (
	"SOCIAL/internal/configs"
	"SOCIAL/internal/db"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"database/sql"
	"log"
)

func main() {
	cfg, err := configs.LoadConfig()
	if err != nil {
		log.Panic(err)
		return
	}
	log.Println(cfg.Db.Addr)
	dab, err := db.NewDbConnection(cfg)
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
	storage := store.NewStorage(dab)
	err = db.Seed(service.NewService(storage), dab)
	if err != nil {
		log.Printf("Error while running seed with error %v", err)
		return
	}
}
