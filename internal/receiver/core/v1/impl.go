package core

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redemption-framework/backend/internal/app"
	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
	"github.com/redemption-framework/backend/internal/service/http/server/response"
	"github.com/redemption-framework/backend/internal/service/logger"
)

var (
	log = logger.Logger
)

type impl struct {
	app app.App
}

func ProvideReceiver(app app.App) Receiver {
	return &impl{
		app: app,
	}
}

func (im *impl) testPath(c *gin.Context) {
	ctx := c.MustGet("ctx").(context.Context)
	log(ctx).Info("Test endpoint called")

	response.ResSuccess(c, http.StatusOK, "Test successful")
}

func (im *impl) GetRouteInfos() []receiver.RouteInfo {
	// Define the API routes available through this receiver
	return []receiver.RouteInfo{
		{
			Method:      http.MethodGet,
			Path:        "/v1/test",
			Middlewares: []gin.HandlerFunc{},
			Handler:     im.testPath,
		},
	}
}
