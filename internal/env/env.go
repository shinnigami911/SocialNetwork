package env

import (
	"log"
	"os"
	"strconv"
)

func GetString(key string, fallback string) string {
	log.Println("server check port %s", key)
	val, ok := os.LookupEnv(key)
	if !ok {
		log.Println("server check port %s", ok)
		return fallback
	}
	log.Println("server check port %s", val)

	return val
}

func GetInt(key string, fallback int) int {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	valInt, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return valInt
}
