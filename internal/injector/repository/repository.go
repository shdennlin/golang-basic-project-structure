package repository

import (
	"github.com/google/wire"

	"github.com/redemption-framework/backend/internal/repository/postgresql"
)

var RepoSet = wire.NewSet(
	postgresql.ProvidePostgreSqlRepo,
)
