package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const OriginDomain = "ksyun.com"

func CrossOriginMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == "" {
			c.Next()
			return
		}

		if !strings.HasSuffix(origin, "."+OriginDomain) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "POST,GET,OPTIONS,DELETE")
		c.Header("Access-Control-Allow-Headers", "Cookie,Host,x-requested-with,content-type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
