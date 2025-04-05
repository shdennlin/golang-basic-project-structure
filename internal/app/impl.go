package app

import (
	repo "github.com/redemption-framework/backend/internal/repository"
	"github.com/redemption-framework/backend/internal/service/logger"
)

var (
	log = logger.Logger
)

type impl struct {
	repo repo.Repository
}

func ProvideApp(repo repo.Repository) App {
	im := &impl{
		repo: repo,
	}
	return im
}
