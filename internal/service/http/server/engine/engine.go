package engine

import (
	"net/http"

	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
)

type Config struct {
	Port          int
	EnableProfile bool
	EnableMock    bool
	EnableSwagger bool
}

type HttpEngine interface {
	Init(r receiver.Router)
	StartServer()
	StopServer()
	ServeHTTP(w http.ResponseWriter, req *http.Request)
}
