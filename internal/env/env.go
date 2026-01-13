package env

import (
	"log"
	"os"
	"strconv"
)

func GetString(key string, fallback string) string {
	log.Printf("server check  %s", key)
	val, ok := os.LookupEnv(key)
	if !ok {
		log.Printf("server check %s", ok)
		return fallback
	}
	log.Printf("server check %s", val)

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
