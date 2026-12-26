package middleware

import (
	"strings"

	"github.com/IzomSoftware/Kopler/configuration"
	"github.com/IzomSoftware/Kopler/response"
	"github.com/gin-gonic/gin"
)

func UserAgentCheck(useragent string, reverseProxyConfig configuration.ReverseProxyMode) gin.HandlerFunc {
	return func(c *gin.Context) {
		if useragent == "" {
			c.Next()
			return
		}

		headerAgent := c.GetHeader("User-Agent")

		if !strings.EqualFold(headerAgent, useragent) {
			response.AbortForbidden(c, reverseProxyConfig)
			return
		}

		c.Next()
	}
}
