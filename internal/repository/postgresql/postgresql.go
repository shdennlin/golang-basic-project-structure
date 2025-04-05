package postgresql

import (
	repo "github.com/redemption-framework/backend/internal/repository"
	"github.com/redemption-framework/backend/internal/service/logger"

	"gorm.io/gorm"
)

var (
	log = logger.Logger
)

type postgresqlRepo struct {
	db *gorm.DB
}

func ProvidePostgreSqlRepo(db *gorm.DB) repo.Repository {
	return &postgresqlRepo{
		db: db,
	}
}
