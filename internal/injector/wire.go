//go:build wireinject
// +build wireinject

package injector

import (
	"github.com/redemption-framework/backend/config"
	"github.com/redemption-framework/backend/internal/injector/app"
	"github.com/redemption-framework/backend/internal/injector/receiver"
	"github.com/redemption-framework/backend/internal/injector/repository"
	"github.com/redemption-framework/backend/internal/injector/service"

	"github.com/google/wire"
)

func BuildServerInjector(cfg config.Config) (*Injector, func(), error) {
	wire.Build(
		// http
		service.InitGinEngine,
		service.RouteSet,

		// service providers
		service.InitPostgreSQL,

		// Domain providers
		receiver.Set,
		receiver.ProvideReceiverList,

		// app
		app.Set,

		// domain
		repository.RepoSet,

		// Injector
		Set,
	)
	return new(Injector), nil, nil
}
