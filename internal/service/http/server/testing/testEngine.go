package testing

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const (
	// DefaultBody is the default response body of ServeHTTP
	DefaultBody = "default mock response body"
	// DefaultPath is the default request path of ServeHTTP
	DefaultPath = "/test"
)

type server struct {
	router      *gin.Engine
	middlewares []gin.HandlerFunc
	reqHeader   http.Header
}

// ServeHTTP sets a fake http server and sends a request to that server.
func ServeHTTP(t *testing.T, options ...func(*server)) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	s := server{
		router:    gin.New(),
		reqHeader: http.Header(map[string][]string{}),
	}
	body := "{}"
	method := http.MethodGet

	// Set options
	for _, option := range options {
		option(&s)
	}
	s.router.Use(s.middlewares...)
	s.router.Handle(method, DefaultPath, func(c *gin.Context) {
		// Make sure request body will not be changed during middleware
		b, err := io.ReadAll(c.Request.Body)
		assert.NoError(t, err)
		assert.Equal(t, body, string(b))
		c.String(http.StatusOK, DefaultBody)
	})

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(method, DefaultPath, strings.NewReader(body))
	w.Code = -1
	r.Header = s.reqHeader
	s.router.ServeHTTP(w, r)
	return w
}

// AddReqHeader adds key value pair into request header.
func AddReqHeader(key, value string) func(*server) {
	return func(s *server) {
		s.reqHeader.Add(key, value)
	}
}

// Middleware specifies gin middlewares to the fake server.
func Middleware(middlewares ...gin.HandlerFunc) func(*server) {
	return func(s *server) {
		s.middlewares = middlewares
	}
}
