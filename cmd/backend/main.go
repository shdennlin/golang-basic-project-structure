package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/redemption-framework/backend/config"
	"github.com/redemption-framework/backend/internal/injector"
	"github.com/redemption-framework/backend/internal/service/logger"

	log "github.com/sirupsen/logrus"
)

func main() {
	logger.New()
	config.InitConfigs()

	inj, _, err := injector.BuildServerInjector(*config.C)
	if err != nil {
		log.WithField("error", err).Fatal("Build injector error")
	}

	// Start HTTP server
	inj.HttpEngine.StartServer()

	// Wait for signal to gracefully shut down the servers
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	<-done

	log.Info("Shutting down servers...")
	inj.HttpEngine.StopServer()
	log.Info("Servers gracefully stopped")
}
