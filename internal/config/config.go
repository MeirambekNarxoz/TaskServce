package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL string
	Port        string `mapstructure:"PORT"`
}

func LoadConfig() (*Config, error) {
	// указываем Viper путь к .env файлу
	viper.SetConfigFile(".env")

	// читаем файл
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading .env file: %v", err)
	}

	// теперь автоматом подхватываем переменные окружения
	viper.AutomaticEnv()

	dbHost := viper.GetString("DB_HOST")
	dbPort := viper.GetString("DB_PORT")
	dbUser := viper.GetString("DB_USER")
	dbPassword := viper.GetString("DB_PASSWORD")
	dbName := viper.GetString("DB_NAME")
	port := viper.GetString("PORT")

	databaseURL := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	var cfg Config
	cfg.DatabaseURL = databaseURL
	cfg.Port = port

	return &cfg, nil
}
