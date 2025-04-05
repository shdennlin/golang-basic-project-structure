package service

import (
	"github.com/redemption-framework/backend/config"
	"github.com/redemption-framework/backend/internal/service/postgresql"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func InitPostgreSQL(cfg config.Config) *gorm.DB {
	client, err := postgresql.Init(cfg.PostgreSQL)
	if err != nil {
		log.WithField("err", err).Errorf("failed to connect to mysql err: %v\n", err)
		log.Panic(err)
	}
	return client
}
