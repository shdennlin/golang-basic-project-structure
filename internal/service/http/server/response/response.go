package response

import (
	"github.com/gin-gonic/gin"
)

type FailResult struct {
	Code ErrCode `json:"errCode"`
	Msg  string  `json:"errMessage"`
}

func ResSuccess(c *gin.Context, status int, v interface{}) {
	ResJSON(c, status, v)
}

func ResFailResult(c *gin.Context, status int, errCode ErrCode, msg string) {
	ResJSON(c, status, FailResult{
		Code: errCode,
		Msg:  msg,
	})
}

func ResFailResultWithAppError(c *gin.Context, apiErr *AppError) {
	ResJSON(c, apiErr.Code, FailResult{
		Code: apiErr.ErrCode,
		Msg:  apiErr.Message,
	})
}

func ResJSON(c *gin.Context, status int, v interface{}) {
	c.Writer.Header().Add("Content-Type", "application/json")
	c.AbortWithStatusJSON(status, v)
}
