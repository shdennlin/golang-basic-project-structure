package service

import (
	"github.com/google/wire"

	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
)

var RouteSet = wire.NewSet(receiver.GinRouterSet)
