package app

import (
	"github.com/google/wire"

	"github.com/redemption-framework/backend/internal/app"
)

var Set = wire.NewSet(
	app.ProvideApp,
)
