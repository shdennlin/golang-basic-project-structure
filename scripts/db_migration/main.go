package main

import (
	log "github.com/sirupsen/logrus"

	"github.com/redemption-framework/backend/config"
	"github.com/redemption-framework/backend/internal/service/logger"
	"github.com/redemption-framework/backend/internal/service/postgresql"
)

var redemptionTables = []interface{}{}

func main() {
	logger.New()
	config.InitConfigs()
	client, err := postgresql.Init(config.C.PostgreSQL)
	if err != nil {
		log.Panic(err)
	}
	if err := client.AutoMigrate(redemptionTables...); err != nil {
		log.Panic(err)
	}
}
