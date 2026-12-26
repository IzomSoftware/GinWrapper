package middleware

import (
	"fmt"

	"github.com/IzomSoftware/Kopler/cidr"
	"github.com/IzomSoftware/Kopler/configuration"
	"github.com/IzomSoftware/Kopler/logger"
	"github.com/IzomSoftware/Kopler/response"
	"github.com/IzomSoftware/Kopler/storage/redis"
	"github.com/gin-gonic/gin"
)

func BanCheck(redis *redis.Storage, config configuration.ReverseProxyMode) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := cidr.GetIP(c, config)
		banned, err := redis.Exists(fmt.Sprintf("ban:%s", ip))
		if err != nil {
			logger.Error("ban.go: ban check failed", "ip", ip, "err", err)
			response.AbortInternalError(c, config)
			return
		}
		if banned {
			response.AbortForbidden(c, config)
			return
		}
		c.Next()
	}
}
