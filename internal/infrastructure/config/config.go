package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() Config {
	_ = godotenv.Load()
	cfg := Config{
		DatabaseURL: getKey("DATABASE_URL"),
		Port:        getKey("PORT"),
	}
	if err := cfg.validate(); err != nil {
		log.Fatal(err)
	}
	return cfg
}
func (c *Config) validate() error {
	required := map[string]string{
		"DATABASE_URL": c.DatabaseURL,
		"PORT":         c.Port,
	}
	for k, v := range required {
		if v == "" {
			return fmt.Errorf("missing env var :%s", k)
		}
	}
	return nil
}

func getKey(key string) string {
	return os.Getenv(key)
}
