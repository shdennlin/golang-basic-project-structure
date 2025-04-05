package service

import (
	"github.com/redemption-framework/backend/config"
	httpEngine "github.com/redemption-framework/backend/internal/service/http/server/engine"
	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
)

func InitGinEngine(r receiver.Router, config config.Config) httpEngine.HttpEngine {
	engine := httpEngine.NewGin(config.Http)
	engine.Init(r)
	return engine
}
