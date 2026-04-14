package app

import "os"

type Config struct {
	BotToken string
	DBPath   string
}

func LoadConfig() Config {
	cfg := Config{
		BotToken: getEnv("BOT_TOKEN", "tg_bot_token"),
		DBPath:   getEnv("DB_PATH", "./data/app.db"),
	}

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
