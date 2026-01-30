package main

import (
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/db"
	"github.com/shinnigami911/SocialNetwork/internal/service"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"github.com/shinnigami911/SocialNetwork/internal/store/cache"
	"database/sql"
	"github.com/redis/go-redis/v9"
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
	var rdb *redis.Client
	if cfg.Rediscfg.Enabled {
		rdb = cache.NewRedisClient(cfg.Rediscfg.Addr, cfg.Rediscfg.Password, cfg.Rediscfg.Db)
	}
	cacheStorage := cache.NewRedisStorage(rdb)
	err = db.Seed(service.NewService(storage, cacheStorage), dab)
	if err != nil {
		log.Printf("Error while running seed with error %v", err)
		return
	}
}
