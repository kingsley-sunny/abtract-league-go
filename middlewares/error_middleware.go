package middlewares

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		// check if errors is added to the context
		if len(ctx.Errors) > 0 {
			// use the last error
			err := ctx.Errors.Last().Err

			// get the error type and status code from the error
			statusCode := ctx.Errors.Last().Meta

			// Get the error name (e.g., "Bad Request", "Internal Server Error")
			errorName := "Unknown Error"
			if code, ok := statusCode.(int); ok {
				errorName = http.StatusText(code)
			}

			fmt.Println("errorType", ctx.Errors.Last())

			ctx.JSON(statusCode.(int), gin.H{"message": err.Error(), "success": false, "error": errorName, "statusCode": statusCode, "timestamp": time.Now().Format(time.RFC3339), "path": ctx.Request.URL.Path})
		} else {
			ctx.Next()
		}
	}
}
