package middleware

import (
	"github.com/IzomSoftware/Kopler/configuration"
	"github.com/IzomSoftware/Kopler/logger"
	"github.com/gin-gonic/gin"
)

func Logging(config configuration.ReverseProxyMode) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.LogConnection(c, config)
		c.Next()
	}
}
