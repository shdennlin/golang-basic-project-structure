package receiver

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"

	"github.com/redemption-framework/backend/internal/service/http/server/middleware"
	"github.com/redemption-framework/backend/internal/service/http/server/response"
)

var GinRouterSet = wire.NewSet(ProvideRouteV1, wire.Bind(new(Router), new(*GinRouter)))

type GinRouter struct {
	routesInfo []RouteInfo
}

func (r *GinRouter) RegisterAPI(engine interface{}) {
	ginEngine := engine.(*gin.Engine)
	registerDefaultAPI(ginEngine)
	ginEngine.Use(middleware.AddContext)
	for _, routeInfo := range r.routesInfo {
		ginEngine.Handle(routeInfo.Method, r.generatePath(routeInfo), routeInfo.GetFlow()...)
	}
}

func (r *GinRouter) GetRoutesInfo() []RouteInfo {
	return r.routesInfo
}

func ProvideRouteV1(receivers ...Receiver) *GinRouter {
	return &GinRouter{
		routesInfo: extractRouteInfo(receivers...),
	}
}

func (r *GinRouter) PrefixPath() string {
	prefixes := []string{
		"api",
	}
	return strings.Join(prefixes, "/")
}

func (r *GinRouter) generatePath(routeInfo RouteInfo) string {
	paths := []string{r.PrefixPath(), routeInfo.Path}
	return strings.Join(paths, "/")
}

func extractRouteInfo(receivers ...Receiver) []RouteInfo {
	var routeInfos []RouteInfo

	for _, rec := range receivers {
		routeInfos = append(routeInfos, rec.GetRouteInfos()...)
	}

	return routeInfos
}

// registerDefaultAPI is only for registering non-business APIs that the system needs. e.g, monitor, health status,...
func registerDefaultAPI(engine *gin.Engine) {
	defaultRoutInfo := RouteInfo{
		Method: http.MethodGet,
		Path:   "health",
		Handler: func(context *gin.Context) {
			response.ResSuccess(context, http.StatusOK, struct {
				Status string `json:"status"`
			}{
				Status: "ok",
			})
		},
	}
	engine.Handle(defaultRoutInfo.Method, defaultRoutInfo.Path, defaultRoutInfo.GetFlow()...)
}
