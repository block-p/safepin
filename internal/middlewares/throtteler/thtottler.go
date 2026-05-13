package throtteler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

var EventStore = make(map[string]*rate.Limiter)

func NewRatelimiter(r rate.Limit, b int) func() gin.HandlerFunc {
	return func() gin.HandlerFunc {

		return func(ctx *gin.Context) {
			ip := ctx.ClientIP()
			if _, exists := EventStore[ip]; !exists {
				EventStore[ip] = rate.NewLimiter(r, b)
			}
			limiter := EventStore[ip]
			if !limiter.Allow() {
				ctx.JSON(http.StatusTooManyRequests, nil)
				ctx.Abort()
				return
			}
			ctx.Next()

		}
	}

}
