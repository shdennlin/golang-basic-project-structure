package config

import (
	"os"

	httpEngine "github.com/redemption-framework/backend/internal/service/http/server/engine"
	"github.com/redemption-framework/backend/internal/service/postgresql"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const (
	fileType = "yaml"
)

var (
	C        = new(Config)
	filePath string
)

type AppConfig struct {
	RunMode string
}

type Config struct {
	App        AppConfig
	Http       httpEngine.Config
	PostgreSQL postgresql.Config
}

// getEnv fetches the value from the environment or returns a fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func init() {
	filePath = getEnv("CONFIG_FILE", "./config/config.yaml")
}

func InitConfigs(file ...string) {
	log.Info("Config init")
	if len(file) > 0 {
		filePath = file[0]
	}

	fromFile(fileType, filePath)
}

func fromFile(fileType string, filePath string) {
	viper.SetConfigType(fileType)
	viper.SetConfigFile(filePath)

	if err := viper.ReadInConfig(); err != nil {
		log.Panic("Read configs error, reason:" + err.Error())
	}

	if err := viper.Unmarshal(&C); err != nil {
		log.Panic("Unmarshal error: " + err.Error())
	}
}
