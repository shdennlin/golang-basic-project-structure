package receiver

import (
	"time"

	"github.com/gin-contrib/cors"
)

// CorsConfig generates a config to use in gin cors middleware based on server configuration
func CorsConfig() cors.Config {
	corsConf := cors.Config{
		MaxAge:                 12 * time.Hour,
		AllowWildcard:          true,
		AllowBrowserExtensions: true,
		AllowWebSockets:        true,
	}

	// TODO: add mode.IsDev selctor
	corsConf.AllowAllOrigins = true
	corsConf.AllowMethods = []string{"GET", "POST", "DELETE", "PATCH", "OPTIONS", "PUT"}
	corsConf.AllowHeaders = []string{"Authorization", "Content-Type", "Upgrade", "Origin",
		"Connection", "Accept-Encoding", "Accept-Language", "Host"}

	return corsConf
}
