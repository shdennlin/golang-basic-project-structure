package engine

import (
	"context"
	"fmt"
	"net/http"
	"time"

	//"github.com/gin-contrib/pprof"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/redemption-framework/backend/internal/service/http/server/receiver"
)

type Engine struct {
	server *http.Server
	config Config
}

func NewGin(config Config) *Engine {
	return &Engine{
		config: config,
	}
}

func (g *Engine) Init(r receiver.Router) {
	app := gin.Default()
	app.Use(cors.New(receiver.CorsConfig()))
	r.RegisterAPI(app)
	if g.config.EnableSwagger {
		wrapSwagger(app)
	}

	g.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", g.config.Port),
		Handler:      app,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
}

func (g *Engine) StartServer() {
	go func() {
		if err := g.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithField("err", err).Panic("listen and serve failed")
		}
	}()
}

func (g *Engine) StopServer() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := g.server.Shutdown(ctx); err != nil {
		logrus.WithField("err", err).Panic("server forced to shutdown")
	}
}

func (g *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	g.server.Handler.ServeHTTP(w, req)
}

// WrapSwagger adds an endpoint for swagger
func wrapSwagger(router *gin.Engine) {
	router.LoadHTMLGlob("./api/openAPI/index.html")
	router.StaticFile("/api", "./api/openAPI/api.yaml")
	router.GET("/swagger", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})
}
