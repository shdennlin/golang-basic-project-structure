package request

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var (
	bindingMap = map[string]func(c *gin.Context, req interface{}) error{
		http.MethodGet:   withQueryMethod,
		http.MethodPost:  withMutationMethod,
		http.MethodPut:   withMutationMethod,
		http.MethodPatch: withMutationMethod,
		// Discourage to using request body in DELETE. So ignore request body
		http.MethodDelete: withQueryMethod,
	}
)

//BindRequestParams bind request parameters. Include headers, query parameters, json body.
func BindRequestParams(c *gin.Context, req interface{}) error {
	//bind request params
	f := bindingMap[c.Request.Method]
	if err := f(c, req); err != nil {
		return err
	}
	return nil
}

func withQueryMethod(c *gin.Context, req interface{}) error {
	if err := c.ShouldBindHeader(req); err != nil {
		return err
	}
	if err := c.ShouldBindUri(req); err != nil {
		return err
	}
	if err := c.ShouldBindQuery(req); err != nil {
		return err
	}
	return nil
}

func withMutationMethod(c *gin.Context, req interface{}) error {
	if err := c.ShouldBindJSON(req); err != nil {
		return errors.New("invalid request body")
	}
	if err := withQueryMethod(c, req); err != nil {
		return err
	}

	return nil
}
