package base

import (
	"time"

	"github.com/gin-gonic/gin"
)

type BaseController struct {
}

func (c *BaseController) TransformResponse(ctx *gin.Context, data any, opts ...any) {
	var message string
	var statusCode int = 200 // default to 200 OK

	if len(opts) > 0 {
		if msg, ok := opts[0].(string); ok {
			message = msg
		}
	}
	if len(opts) > 1 {
		if code, ok := opts[1].(int); ok {
			statusCode = code
		}
	}

	ctx.JSON(statusCode, gin.H{"message": message, "data": data, "statusCode": statusCode, "success": true, "timestamp": time.Now().Format(time.RFC3339), "path": ctx.Request.URL.Path})

}

func (c *BaseController) TransformErrorResponse(ctx *gin.Context, err error, opts ...any) {
	var message string
	var statusCode int = 400 // default to 400 Bad Request

	if len(opts) > 0 {
		if msg, ok := opts[0].(string); ok {
			message = msg
		}
	}

	if len(opts) > 1 {
		if code, ok := opts[1].(int); ok {
			statusCode = code
		}
	}

	ctx.JSON(statusCode, gin.H{"message": message, "error": err.Error(), "statusCode": statusCode, "success": false, "timestamp": time.Now().Format(time.RFC3339), "path": ctx.Request.URL.Path})
}
