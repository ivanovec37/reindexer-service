package config

import (
	"github.com/spf13/viper"
	"log"
	"strings"
)

type Config struct {
	Server struct {
		Port string `mapstructure:"port"`
		Host string `mapstructure:"host"`
	} `mapstructure:"server"`

	Reindexer struct {
		DSN      string `mapstructure:"dsn"`
		Database string `mapstructure:"database"`
		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`
	} `mapstructure:"reindexer"`

	Cache struct {
		TTLMinutes int `mapstructure:"ttl_minutes"`
	} `mapstructure:"cache"`

	Pagination struct {
		DefaultLimit int `mapstructure:"default_limit"`
		MaxLimit     int `mapstructure:"max_limit"`
	} `mapstructure:"pagination"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	// Конфигурация по умолчанию
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("reindexer.dsn", "cproto://127.0.0.1:6534")
	v.SetDefault("reindexer.database", "reindexer_service")
	v.SetDefault("cache.ttl_minutes", 15)
	v.SetDefault("pagination.default_limit", 10)
	v.SetDefault("pagination.max_limit", 100)

	// Чтение YAML файла
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")

	if err := v.ReadInConfig(); err != nil {
		log.Printf("No config file found: %s, using defaults and env vars", err)
	}

	// Переопределение через Environment variables
	v.SetEnvPrefix("REINDEXER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Маппинг env переменных
	v.BindEnv("server.port", "REINDEXER_SERVER_PORT")
	v.BindEnv("server.host", "REINDEXER_SERVER_HOST")
	v.BindEnv("reindexer.dsn", "REINDEXER_DSN")
	v.BindEnv("reindexer.database", "REINDEXER_DATABASE")
	v.BindEnv("reindexer.username", "REINDEXER_USERNAME")
	v.BindEnv("reindexer.password", "REINDEXER_PASSWORD")
	v.BindEnv("cache.ttl_minutes", "REINDEXER_CACHE_TTL")
	v.BindEnv("pagination.default_limit", "REINDEXER_PAGINATION_DEFAULT_LIMIT")
	v.BindEnv("pagination.max_limit", "REINDEXER_PAGINATION_MAX_LIMIT")

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
